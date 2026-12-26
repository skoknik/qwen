// Package golem — экстрактор Golem.de (1-to-1 аналог yt_dlp/extractor/golem.py).
package golem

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

func (e *Extractor) Name() string { return "golem" }

func (e *Extractor) Domains() []string {
	return []string{"golem.de", "www.golem.de", "video.golem.de"}
}

var reGolemID = regexp.MustCompile(`/(\d+)\.html`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reGolemID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reGolemID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID Golem.de из %s", u)
	}
	id := m[1]
	apiURL := "https://video.golem.de/xml/" + id + "/"
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("Golem XML API: %w", err)
	}
	return ParseVideoXML(raw, id, u.String())
}

type golemXML struct {
	Title    string  `xml:"title"`
	Playtime float64 `xml:"playtime"`
	High     struct {
		URL    string `xml:"url"`
		Width  int    `xml:"width"`
		Height int    `xml:"height"`
	} `xml:"high"`
	Medium struct {
		URL    string `xml:"url"`
		Width  int    `xml:"width"`
		Height int    `xml:"height"`
	} `xml:"medium"`
}

// ParseVideoXML разбирает XML видео Golem.de.
func ParseVideoXML(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	var doc golemXML
	if err := xml.Unmarshal(data, &doc); err != nil {
		return nil, fmt.Errorf("разбор XML Golem: %w", err)
	}
	info := &model.VideoInfo{
		ID:         id,
		Title:      doc.Title,
		Duration:   doc.Playtime,
		Uploader:   "Golem.de",
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "golem",
	}
	if doc.High.URL != "" {
		info.Formats = append(info.Formats, model.Format{
			ID:       "high",
			URL:      doc.High.URL,
			Ext:      "mp4",
			Protocol: "https",
			Width:    doc.High.Width,
			Height:   doc.High.Height,
			HasVideo: true,
			HasAudio: true,
			Quality:  10000 + doc.High.Height,
		})
	}
	if doc.Medium.URL != "" {
		info.Formats = append(info.Formats, model.Format{
			ID:       "medium",
			URL:      doc.Medium.URL,
			Ext:      "mp4",
			Protocol: "https",
			Width:    doc.Medium.Width,
			Height:   doc.Medium.Height,
			HasVideo: true,
			HasAudio: true,
			Quality:  10000 + doc.Medium.Height,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки Golem %s не найдены", id)
	}
	return info, nil
}
