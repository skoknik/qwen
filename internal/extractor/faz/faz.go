// Package faz — экстрактор Frankfurter Allgemeine faz.net (1-to-1 аналог yt_dlp/extractor/faz.py).
package faz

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

func (e *Extractor) Name() string { return "faz" }

func (e *Extractor) Domains() []string {
	return []string{"faz.net", "www.faz.net"}
}

var reFAZID = regexp.MustCompile(`-(\d{7,})\.html`)
var reFAZXML = regexp.MustCompile(`(https?://[^"' ]+\.xml)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reFAZID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reFAZID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID FAZ из %s", u)
	}
	page, err := opts.Client.GetContext(ctx, u.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("загрузка FAZ: %w", err)
	}
	xm := reFAZXML.FindSubmatch(page)
	if xm == nil {
		return nil, fmt.Errorf("XML видео FAZ %s не найден", m[1])
	}
	raw, err := opts.Client.GetContext(ctx, string(xm[1]), nil)
	if err != nil {
		return nil, fmt.Errorf("FAZ XML: %w", err)
	}
	return ParseVideoXML(raw, m[1], u.String())
}

type fazXML struct {
	Title     string  `xml:"HEADLINE"`
	Duration  float64 `xml:"DURATION"`
	Encodings []struct {
		Filename string `xml:"FILENAME"`
		Codec    string `xml:"CODEC"`
		Width    int    `xml:"WIDTH"`
		Height   int    `xml:"HEIGHT"`
	} `xml:"ENCODINGS>ENCODING"`
}

// ParseVideoXML разбирает XML видео FAZ.net.
func ParseVideoXML(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	var doc fazXML
	if err := xml.Unmarshal(data, &doc); err != nil {
		return nil, fmt.Errorf("разбор XML FAZ: %w", err)
	}
	info := &model.VideoInfo{
		ID:         id,
		Title:      doc.Title,
		Duration:   doc.Duration,
		Uploader:   "FAZ",
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "faz",
	}
	for i, enc := range doc.Encodings {
		if enc.Filename == "" {
			continue
		}
		info.Formats = append(info.Formats, model.Format{
			ID:       fmt.Sprintf("faz-%d", i),
			URL:      enc.Filename,
			Ext:      "mp4",
			Protocol: "https",
			Width:    enc.Width,
			Height:   enc.Height,
			HasVideo: true,
			HasAudio: true,
			Quality:  10000 + enc.Height,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки FAZ %s не найдены", id)
	}
	return info, nil
}
