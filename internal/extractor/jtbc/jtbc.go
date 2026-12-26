// Package jtbc — экстрактор JTBC tv.jtbc.co.kr (1-to-1 аналог yt_dlp/extractor/jtbc.py).
package jtbc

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

func (e *Extractor) Name() string { return "jtbc" }

func (e *Extractor) Domains() []string {
	return []string{"jtbc.co.kr", "tv.jtbc.co.kr", "news.jtbc.co.kr"}
}

var reJTBCID = regexp.MustCompile(`(?:/clip/|/vod/|article_id=)(VO\d+|NB\d+|\d{6,})`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reJTBCID.MatchString(u.String())
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reJTBCID.FindStringSubmatch(u.String())
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID JTBC из %s", u)
	}
	id := m[1]
	apiURL := "https://api-tv.jtbc.co.kr/vod/v1/player/" + id
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("JTBC API: %w", err)
	}
	return ParseVodJSON(raw, id, u.String())
}

type jtbcResp struct {
	VodID       string  `json:"vodId"`
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	Thumbnail   string  `json:"thumbnailUrl"`
	Program     string  `json:"programTitle"`
	Streams     []struct {
		Quality string `json:"quality"`
		URL     string `json:"url"`
		Type    string `json:"type"`
	} `json:"streams"`
}

// ParseVodJSON разбирает JSON видеоплеера JTBC.
func ParseVodJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var resp jtbcResp
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("разбор JSON JTBC: %w", err)
	}
	id := resp.VodID
	if id == "" {
		id = fallbackID
	}
	info := &model.VideoInfo{
		ID:          id,
		Title:       resp.Title,
		Description: resp.Description,
		Duration:    resp.Duration,
		Thumbnail:   resp.Thumbnail,
		Series:      resp.Program,
		Uploader:    "JTBC",
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "jtbc",
	}
	for i, s := range resp.Streams {
		if s.URL == "" {
			continue
		}
		proto := "https"
		if s.Type == "hls" {
			proto = "m3u8"
		}
		fid := s.Quality
		if fid == "" {
			fid = fmt.Sprintf("jtbc-%d", i)
		}
		info.Formats = append(info.Formats, model.Format{
			ID:       fid,
			Label:    s.Quality,
			URL:      s.URL,
			Ext:      "mp4",
			Protocol: proto,
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки JTBC %s не найдены", id)
	}
	return info, nil
}
