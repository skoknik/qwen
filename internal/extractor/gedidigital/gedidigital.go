// Package gedidigital — экстрактор GEDI Digital (La Repubblica, La Stampa, Deejay, L'Espresso) (1-to-1 аналог yt_dlp/extractor/gedidigital.py).
package gedidigital

import (
	"context"
	"fmt"
	"net/url"
	"regexp"

	"github.com/godl/godl/internal/extractor"
	"github.com/godl/godl/internal/model"
)

func init() { extractor.Register(&Extractor{}) }

type Extractor struct{}

func (e *Extractor) Name() string { return "gedidigital" }

func (e *Extractor) Domains() []string {
	return []string{"video.repubblica.it", "video.lastampa.it", "video.deejay.it", "video.espresso.repubblica.it"}
}

var reGediPath = regexp.MustCompile(`/[^/]+/[^/]+/(\d+)/(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reGediPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "gedidigital"
	if m := reGediPath.FindStringSubmatch(u.Path); m != nil {
		id = m[2]
	}
	htmlDoc, err := extractor.DownloadWebpage(ctx, u.String(), opts, nil)
	if err != nil {
		return nil, fmt.Errorf("GEDIDigital: %w", err)
	}
	return ParsePageHTML(htmlDoc, id, u.String())
}

var (
	reGediTitle  = regexp.MustCompile(`<meta[^>]+property="og:title"[^>]+content="([^"]+)"`)
	reGediThumb  = regexp.MustCompile(`<meta[^>]+property="og:image"[^>]+content="([^"]+)"`)
	reGediStream = regexp.MustCompile(`format:\s*'(?:hls|mp4)'[^}]*src:\s*'(https?://[^']+)'`)
)

// ParsePageHTML извлекает видеопотоки со страницы GEDI Digital.
func ParsePageHTML(htmlDoc, id, pageURL string) (*model.VideoInfo, error) {
	matches := reGediStream.FindAllStringSubmatch(htmlDoc, -1)
	if len(matches) == 0 {
		return nil, fmt.Errorf("видеопотоки GEDI Digital %s не найдены", id)
	}
	var formats []model.Format
	for i, m := range matches {
		formats = append(formats, model.Format{
			ID:       fmt.Sprintf("gedi-%d", i),
			URL:      m[1],
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080 - i*100,
		})
	}
	title := "GEDI Digital " + id
	if tm := reGediTitle.FindStringSubmatch(htmlDoc); tm != nil {
		title = tm[1]
	}
	thumb := ""
	if im := reGediThumb.FindStringSubmatch(htmlDoc); im != nil {
		thumb = im[1]
	}
	return &model.VideoInfo{
		ID:         id,
		Title:      title,
		Thumbnail:  thumb,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "gedidigital",
		Formats:    formats,
	}, nil
}
