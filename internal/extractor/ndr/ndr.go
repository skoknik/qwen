// Package ndr — экстрактор NDR ndr.de (1-to-1 аналог yt_dlp/extractor/ndr.py).
package ndr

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

func (e *Extractor) Name() string { return "ndr" }

func (e *Extractor) Domains() []string {
	return []string{"ndr.de", "www.ndr.de", "n-joy.de"}
}

var reNDRID = regexp.MustCompile(`/([a-z]+\d+)\.html`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reNDRID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reNDRID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID NDR из %s", u)
	}
	id := m[1]
	apiURL := "https://www.ndr.de/mediathek/mediatheksuche105_broadcast-" + id + "-ardplayer.json"
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("NDR API: %w", err)
	}
	return ParsePlayerJSON(raw, id, u.String())
}

type ndrResp struct {
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	Poster      string  `json:"poster"`
	Streams     []struct {
		URL     string `json:"url"`
		Quality string `json:"quality"`
		Type    string `json:"type"`
	} `json:"streams"`
}

// ParsePlayerJSON разбирает JSON видеоплеера NDR.
func ParsePlayerJSON(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	var resp ndrResp
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("разбор JSON NDR: %w", err)
	}
	info := &model.VideoInfo{
		ID:          id,
		Title:       resp.Title,
		Description: resp.Description,
		Duration:    resp.Duration,
		Thumbnail:   resp.Poster,
		Uploader:    "NDR",
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "ndr",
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
			fid = fmt.Sprintf("ndr-%d", i)
		}
		info.Formats = append(info.Formats, model.Format{
			ID:       fid,
			URL:      s.URL,
			Ext:      "mp4",
			Protocol: proto,
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки NDR %s не найдены", id)
	}
	return info, nil
}
