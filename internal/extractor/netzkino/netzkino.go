// Package netzkino — экстрактор Netzkino (Германия) netzkino.de (1-to-1 аналог yt_dlp/extractor/netzkino.py).
package netzkino

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"regexp"

	"github.com/godl/godl/internal/extractor"
	"github.com/godl/godl/internal/model"
)

func init() { extractor.Register(&Extractor{}) }

type Extractor struct{}

func (e *Extractor) Name() string { return "netzkino" }

func (e *Extractor) Domains() []string {
	return []string{"netzkino.de", "www.netzkino.de"}
}

var reNetzkinoID = regexp.MustCompile(`/(?:filme|movies)/([^/?#]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reNetzkinoID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reNetzkinoID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь slug Netzkino из %s", u)
	}
	apiURL := "https://api.netzkino.de.simplecache.net/capi-2.0a/movies/" + m[1] + ".json?d=www"
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("Netzkino API: %w", err)
	}
	return ParseMovieJSON(raw, m[1], u.String())
}

type netzkinoMovie struct {
	ID           int    `json:"id"`
	Title        string `json:"title"`
	Content      string `json:"content"`
	Thumbnail    string `json:"thumbnail"`
	CustomFields struct {
		Streaming []string `json:"Streaming"`
		Duration  []string `json:"Duration"`
	} `json:"custom_fields"`
}

// ParseMovieJSON разбирает JSON Netzkino API.
func ParseMovieJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var mv netzkinoMovie
	if err := json.Unmarshal(data, &mv); err != nil {
		return nil, fmt.Errorf("разбор JSON Netzkino: %w", err)
	}
	id := fallbackID
	if mv.ID > 0 {
		id = fmt.Sprintf("%d", mv.ID)
	}
	info := &model.VideoInfo{
		ID:          id,
		Title:       mv.Title,
		Description: mv.Content,
		Thumbnail:   mv.Thumbnail,
		Uploader:    "Netzkino",
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "netzkino",
	}
	for i, s := range mv.CustomFields.Streaming {
		if s == "" {
			continue
		}
		hlsURL := s
		if len(s) < 4 || s[:4] != "http" {
			hlsURL = "https://pmd.netzkino-seite.netzkino.de/" + s + ".mp4"
		}
		info.Formats = append(info.Formats, model.Format{
			ID: fmt.Sprintf("stream-%d", i), URL: hlsURL,
			Ext: "mp4", Protocol: "https", HasVideo: true, HasAudio: true, Quality: 10720,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки Netzkino %s не найдены", id)
	}
	return info, nil
}
