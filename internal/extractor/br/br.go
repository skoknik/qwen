// Package br — экстрактор Bayerischer Rundfunk br.de (1-to-1 аналог yt_dlp/extractor/br.py).
package br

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

func (e *Extractor) Name() string { return "br" }

func (e *Extractor) Domains() []string {
	return []string{"br.de", "www.br.de", "br-klassik.de"}
}

var reBRID = regexp.MustCompile(`/(?:video|audio|mediathek)/[^/?#]+-(\d+)\.html`)
var reBRXML = regexp.MustCompile(`dataURL\s*:\s*['"]([^'"]+\.xml)['"]`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reBRID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reBRID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID BR из %s", u)
	}
	page, err := opts.Client.GetContext(ctx, u.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("загрузка BR: %w", err)
	}
	xm := reBRXML.FindSubmatch(page)
	if xm == nil {
		return nil, fmt.Errorf("XML-манифест BR %s не найден", m[1])
	}
	xmlURL := string(xm[1])
	if len(xmlURL) > 0 && xmlURL[0] == '/' {
		xmlURL = "https://www.br.de" + xmlURL
	}
	raw, err := opts.Client.GetContext(ctx, xmlURL, nil)
	if err != nil {
		return nil, fmt.Errorf("BR XML: %w", err)
	}
	return ParseMediaXML(raw, m[1], u.String())
}

type brXML struct {
	Title  string `xml:"video>title"`
	Assets []struct {
		Type        string `xml:"type,attr"`
		DownloadURL string `xml:"downloadUrl"`
		Server      string `xml:"serverPrefix"`
		FrameWidth  int    `xml:"frameWidth"`
		FrameHeight int    `xml:"frameHeight"`
	} `xml:"video>assets>asset"`
}

// ParseMediaXML разбирает XML видео Bayerischer Rundfunk.
func ParseMediaXML(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	var doc brXML
	if err := xml.Unmarshal(data, &doc); err != nil {
		return nil, fmt.Errorf("разбор XML BR: %w", err)
	}
	info := &model.VideoInfo{
		ID:         id,
		Title:      doc.Title,
		Uploader:   "BR",
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "br",
	}
	for i, a := range doc.Assets {
		if a.DownloadURL == "" {
			continue
		}
		proto := "https"
		if a.Type == "HLS" {
			proto = "m3u8"
		}
		info.Formats = append(info.Formats, model.Format{
			ID:       fmt.Sprintf("br-%d", i),
			URL:      a.DownloadURL,
			Ext:      "mp4",
			Protocol: proto,
			Width:    a.FrameWidth,
			Height:   a.FrameHeight,
			HasVideo: true,
			HasAudio: true,
			Quality:  10000 + a.FrameHeight,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки BR %s не найдены", id)
	}
	return info, nil
}
