// Package saitosan — экстрактор Saito-san saitosan.net (1-to-1 аналог yt_dlp/extractor/saitosan.py).
package saitosan

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"regexp"
	"strings"

	"github.com/godl/godl/internal/extractor"
	"github.com/godl/godl/internal/model"
)

func init() { extractor.Register(&Extractor{}) }

type Extractor struct{}

func (e *Extractor) Name() string { return "saitosan" }

func (e *Extractor) Domains() []string {
	return []string{"saitosan.net", "www.saitosan.net"}
}

var reSaitosanID = regexp.MustCompile(`/(?:b|broadcast)/([A-Za-z0-9_-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reSaitosanID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "saitosan"
	if m := reSaitosanID.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := fmt.Sprintf("https://saitosan.net/api/broadcast/%s", url.PathEscape(id))
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("Saitosan: %w", err)
	}
	return ParseBroadcastJSON(raw, id, u.String())
}

type saitosanBroadcast struct {
	Title  string `json:"title"`
	HLSURL string `json:"hls_url"`
	Status string `json:"status"`
	User   struct {
		Name string `json:"name"`
	} `json:"user"`
}

// ParseBroadcastJSON разбирает JSON-метаданные трансляции Saito-san.
func ParseBroadcastJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var b saitosanBroadcast
	if err := json.Unmarshal([]byte(raw), &b); err != nil {
		return nil, fmt.Errorf("разбор JSON Saitosan: %w", err)
	}
	if strings.TrimSpace(b.HLSURL) == "" {
		return nil, fmt.Errorf("поток Saitosan %s не найден", id)
	}
	title := strings.TrimSpace(b.Title)
	if title == "" {
		title = "Saitosan " + id
	}
	return &model.VideoInfo{
		ID:         id,
		Title:      title,
		Uploader:   b.User.Name,
		IsLive:     strings.EqualFold(b.Status, "live"),
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "saitosan",
		Formats: []model.Format{{
			ID:       "saitosan-hls",
			URL:      b.HLSURL,
			Ext:      "m3u8",
			Protocol: "m3u8_native",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		}},
	}, nil
}
