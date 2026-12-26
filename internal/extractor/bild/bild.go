// Package bild — экстрактор BILD bild.de (1-to-1 аналог yt_dlp/extractor/bild.py).
package bild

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

func (e *Extractor) Name() string { return "bild" }

func (e *Extractor) Domains() []string {
	return []string{"bild.de", "www.bild.de"}
}

var reBildID = regexp.MustCompile(`-(\d{6,})\.bild\.html|/video/[^/]+/([0-9a-f]{24})`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reBildID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reBildID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID BILD из %s", u)
	}
	id := m[1]
	if id == "" {
		id = m[2]
	}
	apiURL := "https://www.bild.de/video/clip/" + id + ",view=json.bild.html"
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("BILD API: %w", err)
	}
	return ParseVideoJSON(raw, id, u.String())
}

type bildResp struct {
	Title       string  `json:"title"`
	Description string  `json:"description"`
	DurationSec float64 `json:"durationSec"`
	Poster      string  `json:"poster"`
	ClipList    []struct {
		Srces []struct {
			Src  string `json:"src"`
			Type string `json:"type"`
		} `json:"srces"`
	} `json:"clipList"`
}

// ParseVideoJSON разбирает JSON клипа BILD.
func ParseVideoJSON(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	var resp bildResp
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("разбор JSON BILD: %w", err)
	}
	info := &model.VideoInfo{
		ID:          id,
		Title:       resp.Title,
		Description: resp.Description,
		Duration:    resp.DurationSec,
		Thumbnail:   resp.Poster,
		Uploader:    "BILD",
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "bild",
	}
	for _, clip := range resp.ClipList {
		for i, s := range clip.Srces {
			if s.Src == "" {
				continue
			}
			proto := "https"
			if s.Type == "application/x-mpegURL" {
				proto = "m3u8"
			}
			info.Formats = append(info.Formats, model.Format{
				ID:       fmt.Sprintf("bild-%d", i),
				URL:      s.Src,
				Ext:      "mp4",
				Protocol: proto,
				HasVideo: true,
				HasAudio: true,
				Quality:  10720,
			})
		}
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки BILD %s не найдены", id)
	}
	return info, nil
}
