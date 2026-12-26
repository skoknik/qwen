// Package iqiyi — экстрактор iQIYI iqiyi.com / iq.com (1-to-1 аналог yt_dlp/extractor/iqiyi.py).
package iqiyi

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

func (e *Extractor) Name() string { return "iqiyi" }

func (e *Extractor) Domains() []string {
	return []string{"iqiyi.com", "www.iqiyi.com", "iq.com", "www.iq.com"}
}

var reIQiyiID = regexp.MustCompile(`/(?:v_|play/)([a-zA-Z0-9_-]+)(?:\.html)?`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reIQiyiID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reIQiyiID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID iQIYI из %s", u)
	}
	id := m[1]
	apiURL := "https://pcw-api.iq.com/api/episode/info?tvId=" + url.QueryEscape(id)
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("iQIYI API: %w", err)
	}
	return ParseEpisodeJSON(raw, id, u.String())
}

type iqiyiResp struct {
	Code string `json:"code"`
	Data struct {
		TVId        string `json:"tvId"`
		Name        string `json:"name"`
		Description string `json:"description"`
		Duration    int    `json:"len"`
		AlbumName   string `json:"albumName"`
		ImageURL    string `json:"imageUrl"`
		Streams     []struct {
			URL    string `json:"m3u8"`
			Height int    `json:"height"`
			Bid    int    `json:"bid"`
		} `json:"streams"`
	} `json:"data"`
}

// ParseEpisodeJSON разбирает JSON-ответ iQIYI API.
func ParseEpisodeJSON(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	var r iqiyiResp
	if err := json.Unmarshal(data, &r); err != nil {
		return nil, fmt.Errorf("разбор JSON iQIYI: %w", err)
	}
	d := r.Data
	if d.TVId != "" {
		id = d.TVId
	}
	info := &model.VideoInfo{
		ID:          id,
		Title:       d.Name,
		Description: d.Description,
		Duration:    float64(d.Duration),
		Series:      d.AlbumName,
		Thumbnail:   d.ImageURL,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "iqiyi",
	}
	for i, s := range d.Streams {
		if s.URL == "" {
			continue
		}
		proto := "https"
		if strings.Contains(s.URL, ".m3u8") {
			proto = "m3u8"
		}
		info.Formats = append(info.Formats, model.Format{
			ID:       fmt.Sprintf("iqiyi-%d", i),
			URL:      s.URL,
			Ext:      "mp4",
			Protocol: proto,
			Height:   s.Height,
			HasVideo: true,
			HasAudio: true,
			Quality:  10000 + s.Height,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки iQIYI %s не найдены", id)
	}
	return info, nil
}
