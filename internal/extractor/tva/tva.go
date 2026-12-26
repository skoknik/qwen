// Package tva — экстрактор TVA+ / QUB qub.ca (1-to-1 аналог yt_dlp/extractor/tva.py).
package tva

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

func (e *Extractor) Name() string { return "tva" }

func (e *Extractor) Domains() []string {
	return []string{"qub.ca", "www.qub.ca", "tvaplus.ca", "tvanouvelles.ca"}
}

var reTVAID = regexp.MustCompile(`/tvaplus/[^?#]+/([0-9]+)|/videos/(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reTVAID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reTVAID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID TVA из %s", u)
	}
	id := m[1]
	if id == "" {
		id = m[2]
	}
	apiURL := "https://edge.api.brightcove.com/playback/v1/accounts/5481942443001/videos/" + id
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("TVA API: %w", err)
	}
	return ParseVideoJSON(raw, id, u.String())
}

type tvaResp struct {
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	Description string  `json:"description"`
	DurationMS  float64 `json:"duration"`
	Poster      string  `json:"poster"`
	Sources     []struct {
		Src  string `json:"src"`
		Type string `json:"type"`
	} `json:"sources"`
}

// ParseVideoJSON разбирает Brightcove JSON для TVA+.
func ParseVideoJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var resp tvaResp
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("разбор JSON TVA: %w", err)
	}
	id := resp.ID
	if id == "" {
		id = fallbackID
	}
	info := &model.VideoInfo{
		ID:          id,
		Title:       resp.Name,
		Description: resp.Description,
		Duration:    resp.DurationMS / 1000.0,
		Thumbnail:   resp.Poster,
		Uploader:    "TVA+",
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "tva",
	}
	for i, s := range resp.Sources {
		if s.Src == "" {
			continue
		}
		proto := "https"
		if s.Type == "application/x-mpegURL" {
			proto = "m3u8"
		}
		info.Formats = append(info.Formats, model.Format{
			ID:       fmt.Sprintf("tva-%d", i),
			URL:      s.Src,
			Ext:      "mp4",
			Protocol: proto,
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки TVA %s не найдены", id)
	}
	return info, nil
}
