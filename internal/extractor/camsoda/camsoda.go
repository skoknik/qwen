// Package camsoda — экстрактор CamSoda camsoda.com (1-to-1 аналог yt_dlp/extractor/camsoda.py).
package camsoda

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

func (e *Extractor) Name() string { return "camsoda" }

func (e *Extractor) Domains() []string {
	return []string{"camsoda.com", "www.camsoda.com"}
}

var reCamSodaUser = regexp.MustCompile(`^/([A-Za-z0-9_-]{3,})/?$`)

func (e *Extractor) Accept(u *url.URL) bool {
	if !reCamSodaUser.MatchString(u.Path) {
		return false
	}
	p := strings.Trim(u.Path, "/")
	return p != "about" && p != "login" && p != "signup" && p != "support"
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := strings.Trim(u.Path, "/")
	apiURL := fmt.Sprintf("https://www.camsoda.com/api/v1/video/vtoken/%s", url.PathEscape(id))
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("CamSoda: %w", err)
	}
	return ParseTokenJSON(raw, id, u.String())
}

type camSodaToken struct {
	Token       string   `json:"token"`
	StreamName  string   `json:"stream_name"`
	EdgeServers []string `json:"edge_servers"`
}

// ParseTokenJSON собирает HLS-манифест из ответа vtoken API CamSoda.
func ParseTokenJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var t camSodaToken
	if err := json.Unmarshal([]byte(raw), &t); err != nil {
		return nil, fmt.Errorf("разбор JSON CamSoda: %w", err)
	}
	if len(t.EdgeServers) == 0 || strings.TrimSpace(t.StreamName) == "" {
		return nil, fmt.Errorf("поток CamSoda %s не найден", id)
	}
	hlsURL := fmt.Sprintf("https://%s/%s_v1/index.m3u8?token=%s", t.EdgeServers[0], t.StreamName, url.QueryEscape(t.Token))
	return &model.VideoInfo{
		ID:         id,
		Title:      "CamSoda " + id,
		Uploader:   id,
		AgeLimit:   18,
		IsLive:     true,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "camsoda",
		Formats: []model.Format{{
			ID:       "camsoda-hls",
			URL:      hlsURL,
			Ext:      "m3u8",
			Protocol: "m3u8_native",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		}},
	}, nil
}
