// Package monstercat — экстрактор каталога Monstercat monstercat.com (1-to-1 аналог yt_dlp/extractor/monstercat.py).
package monstercat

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

func (e *Extractor) Name() string { return "monstercat" }

func (e *Extractor) Domains() []string {
	return []string{"monstercat.com", "www.monstercat.com", "player.monstercat.app"}
}

var reMCRelease = regexp.MustCompile(`/release/([A-Za-z0-9_-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reMCRelease.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reMCRelease.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь catalogId Monstercat из %s", u)
	}
	apiURL := "https://player.monstercat.app/api/catalog/release/" + url.PathEscape(m[1])
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("Monstercat API: %w", err)
	}
	return ParseReleaseJSON(raw, m[1], u.String())
}

type mcRelease struct {
	Release struct {
		ID           string `json:"Id"`
		Title        string `json:"Title"`
		ArtistsTitle string `json:"ArtistsTitle"`
		CatalogID    string `json:"CatalogId"`
	} `json:"Release"`
	Tracks []struct {
		ID       string  `json:"Id"`
		Title    string  `json:"Title"`
		Duration float64 `json:"Duration"`
	} `json:"Tracks"`
}

// ParseReleaseJSON разбирает JSON каталога player.monstercat.app.
func ParseReleaseJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var r mcRelease
	if err := json.Unmarshal(data, &r); err != nil {
		return nil, fmt.Errorf("разбор JSON Monstercat: %w", err)
	}
	id := r.Release.CatalogID
	if id == "" {
		id = fallbackID
	}
	info := &model.VideoInfo{
		ID:         id,
		Title:      r.Release.Title,
		Uploader:   r.Release.ArtistsTitle,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "monstercat",
	}
	for i, tr := range r.Tracks {
		if tr.ID == "" {
			continue
		}
		if info.Duration == 0 && tr.Duration > 0 {
			info.Duration = tr.Duration
		}
		streamURL := fmt.Sprintf("https://player.monstercat.app/api/release/%s/track-stream/%s", r.Release.ID, tr.ID)
		info.Formats = append(info.Formats, model.Format{
			ID: fmt.Sprintf("track-%d", i+1), URL: streamURL,
			Ext: "mp3", Protocol: "https", HasVideo: false, HasAudio: true,
			Label: tr.Title, Quality: 320,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("треки Monstercat %s не найдены", id)
	}
	return info, nil
}
