// Package corus — экстрактор сети Corus Entertainment globalnews.ca / globaltv.com (1-to-1 аналог yt_dlp/extractor/corus.py).
package corus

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

func (e *Extractor) Name() string { return "corus" }

func (e *Extractor) Domains() []string {
	return []string{"globalnews.ca", "www.globalnews.ca", "globaltv.com", "www.globaltv.com", "hgtv.ca", "foodnetwork.ca", "history.ca"}
}

var reCorusID = regexp.MustCompile(`/(?:video|watch)/(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reCorusID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reCorusID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID Corus из %s", u)
	}
	id := m[1]
	apiURL := "https://feed.theplatform.com/f/dtjsEC/E22Q5hlM90cb?byId=" + id + "&form=json"
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("Corus feed API: %w", err)
	}
	return ParseFeedJSON(raw, id, u.String())
}

type corusFeed struct {
	Entries []struct {
		ID          string `json:"guid"`
		Title       string `json:"title"`
		Description string `json:"description"`
		Series      string `json:"pl1$show"`
		Thumb       string `json:"plmedia$defaultThumbnailUrl"`
		Content     []struct {
			URL      string  `json:"plfile$url"`
			Format   string  `json:"plfile$format"`
			Duration float64 `json:"plfile$duration"`
			Height   int     `json:"plfile$height"`
		} `json:"media$content"`
	} `json:"entries"`
}

// ParseFeedJSON разбирает JSON фида ThePlatform для Corus.
func ParseFeedJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var f corusFeed
	if err := json.Unmarshal(data, &f); err != nil {
		return nil, fmt.Errorf("разбор JSON Corus: %w", err)
	}
	if len(f.Entries) == 0 {
		return nil, fmt.Errorf("записи Corus %s не найдены", fallbackID)
	}
	en := f.Entries[0]
	id := en.ID
	if id == "" {
		id = fallbackID
	}
	info := &model.VideoInfo{
		ID:          id,
		Title:       en.Title,
		Description: en.Description,
		Series:      en.Series,
		Thumbnail:   en.Thumb,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "corus",
	}
	for i, c := range en.Content {
		if c.URL == "" {
			continue
		}
		if info.Duration == 0 && c.Duration > 0 {
			info.Duration = c.Duration
		}
		proto := "https"
		if c.Format == "M3U" {
			proto = "m3u8"
		}
		info.Formats = append(info.Formats, model.Format{
			ID: fmt.Sprintf("corus-%d", i), URL: c.URL, ManifestURL: c.URL,
			Ext: "mp4", Protocol: proto, Height: c.Height, HasVideo: true, HasAudio: true,
			Quality: 10000 + c.Height,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("медиапотоки Corus %s не найдены", id)
	}
	return info, nil
}
