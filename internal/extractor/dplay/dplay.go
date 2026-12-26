// Package dplay — экстрактор Discovery+ / Dplay (1-to-1 аналог yt_dlp/extractor/dplay.py).
package dplay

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

func (e *Extractor) Name() string { return "dplay" }

func (e *Extractor) Domains() []string {
	return []string{"dplay.com", "www.dplay.com", "discoveryplus.com", "www.discoveryplus.com", "discoveryplus.co.uk"}
}

var reDplayID = regexp.MustCompile(`/(?:video|videos|show|watch)/([^/?#]+(?:/[^/?#]+)?)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reDplayID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reDplayID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь путь Dplay из %s", u)
	}
	slug := m[1]
	apiURL := "https://eu1-prod-direct.discoveryplus.com/playback/v3/videoPlaybackInfo/" + url.PathEscape(slug)
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("Dplay API: %w", err)
	}
	return ParsePlaybackJSON(raw, slug, u.String())
}

type dplayResp struct {
	Data struct {
		ID         string `json:"id"`
		Attributes struct {
			Title       string  `json:"name"`
			Description string  `json:"description"`
			DurationMS  float64 `json:"videoDuration"`
			Series      string  `json:"showName"`
			Streaming   []struct {
				Type string `json:"type"`
				URL  string `json:"url"`
			} `json:"streaming"`
		} `json:"attributes"`
	} `json:"data"`
}

// ParsePlaybackJSON разбирает ответ Dplay / Discovery+ playback v3.
func ParsePlaybackJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var resp dplayResp
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("разбор JSON Dplay: %w", err)
	}
	id := resp.Data.ID
	if id == "" {
		id = fallbackID
	}
	attr := resp.Data.Attributes
	info := &model.VideoInfo{
		ID:          id,
		Title:       attr.Title,
		Description: attr.Description,
		Duration:    attr.DurationMS / 1000.0,
		Series:      attr.Series,
		Uploader:    "Discovery+",
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "dplay",
	}
	for _, s := range attr.Streaming {
		if s.URL == "" {
			continue
		}
		proto := "m3u8"
		ext := "mp4"
		if s.Type == "dash" {
			proto = "dash"
		}
		info.Formats = append(info.Formats, model.Format{
			ID:       s.Type,
			URL:      s.URL,
			Ext:      ext,
			Protocol: proto,
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки Dplay %s не найдены", id)
	}
	return info, nil
}
