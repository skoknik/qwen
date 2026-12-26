// Package ebaumsworld — экстрактор eBaum's World ebaumsworld.com (1-to-1 аналог yt_dlp/extractor/ebaumsworld.py).
package ebaumsworld

import (
	"context"
	"encoding/xml"
	"fmt"
	"net/url"
	"regexp"

	"github.com/godl/godl/internal/extractor"
	"github.com/godl/godl/internal/model"
)

func init() { extractor.Register(&Extractor{}) }

type Extractor struct{}

func (e *Extractor) Name() string { return "ebaumsworld" }

func (e *Extractor) Domains() []string {
	return []string{"ebaumsworld.com", "www.ebaumsworld.com"}
}

var reEBaumsID = regexp.MustCompile(`/videos/[^/?#]+/(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reEBaumsID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reEBaumsID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID eBaum's World из %s", u)
	}
	apiURL := "https://www.ebaumsworld.com/video/player/" + m[1]
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("eBaum's World XML: %w", err)
	}
	return ParsePlayerXML(raw, m[1], u.String())
}

type ebaumsXML struct {
	Title       string `xml:"title"`
	Description string `xml:"description"`
	Username    string `xml:"username"`
	Image       string `xml:"image"`
	File        string `xml:"file"`
}

// ParsePlayerXML разбирает XML ответ ebaumsworld.com/video/player/<id>.
func ParsePlayerXML(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	var cfg ebaumsXML
	if err := xml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("разбор XML eBaum's World: %w", err)
	}
	if cfg.File == "" {
		return nil, fmt.Errorf("видеофайл eBaum's World %s не найден", id)
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       cfg.Title,
		Description: cfg.Description,
		Uploader:    cfg.Username,
		Thumbnail:   cfg.Image,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "ebaumsworld",
		Formats: []model.Format{{
			ID: "mp4", URL: cfg.File,
			Ext: "mp4", Protocol: "https", HasVideo: true, HasAudio: true, Quality: 10720,
		}},
	}, nil
}
