// Package dreisat — экстрактор 3sat Mediathek 3sat.de (1-to-1 аналог yt_dlp/extractor/dreisat.py).
package dreisat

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

func (e *Extractor) Name() string { return "dreisat" }

func (e *Extractor) Domains() []string {
	return []string{"3sat.de", "www.3sat.de"}
}

var re3SatPath = regexp.MustCompile(`/[^/?#]+/[^/?#]+/([^/?#]+-\d+)\.html`)

func (e *Extractor) Accept(u *url.URL) bool {
	return re3SatPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := re3SatPath.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID 3sat из %s", u)
	}
	id := m[1]
	apiURL := "https://api.3sat.de/content/documents/" + url.PathEscape(id) + ".json"
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("3sat API: %w", err)
	}
	return ParseDocumentJSON(raw, id, u.String())
}

type dreiSatResp struct {
	Title       string  `json:"title"`
	Description string  `json:"leadParagraph"`
	Duration    float64 `json:"duration"`
	Streams     []struct {
		URL     string `json:"url"`
		Quality string `json:"quality"`
		Type    string `json:"type"`
	} `json:"streams"`
}

// ParseDocumentJSON разбирает JSON документа 3sat Mediathek.
func ParseDocumentJSON(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	var resp dreiSatResp
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("разбор JSON 3sat: %w", err)
	}
	info := &model.VideoInfo{
		ID:          id,
		Title:       resp.Title,
		Description: resp.Description,
		Duration:    resp.Duration,
		Uploader:    "3sat",
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "dreisat",
	}
	for i, s := range resp.Streams {
		if s.URL == "" {
			continue
		}
		proto := "https"
		quality := 10720 - i*50
		if s.Type == "hls" {
			proto = "m3u8"
			quality = 11080
		}
		fid := s.Quality
		if fid == "" {
			fid = fmt.Sprintf("stream-%d", i)
		}
		info.Formats = append(info.Formats, model.Format{
			ID:       fid,
			URL:      s.URL,
			Ext:      "mp4",
			Protocol: proto,
			HasVideo: true,
			HasAudio: true,
			Quality:  quality,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки 3sat %s не найдены", id)
	}
	return info, nil
}
