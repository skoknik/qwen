// Package ebay — экстрактор eBay Product Video ebay.com (1-to-1 аналог yt_dlp/extractor/ebay.py).
package ebay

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

func (e *Extractor) Name() string { return "ebay" }

func (e *Extractor) Domains() []string {
	return []string{"ebay.com", "www.ebay.com", "ebay.co.uk", "ebay.de"}
}

var reEbayPath = regexp.MustCompile(`/itm/(?:[^/]+/)?(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reEbayPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "ebay"
	if m := reEbayPath.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	htmlDoc, err := extractor.DownloadWebpage(ctx, u.String(), opts, nil)
	if err != nil {
		return nil, fmt.Errorf("eBay: %w", err)
	}
	return ParsePageHTML(htmlDoc, id, u.String())
}

var (
	reEbayTitle  = regexp.MustCompile(`<meta[^>]+property="og:title"[^>]+content="([^"]+)"`)
	reEbayThumb  = regexp.MustCompile(`<meta[^>]+property="og:image"[^>]+content="([^"]+)"`)
	reEbayStream = regexp.MustCompile(`"playlistMap":\{"(?:HLS|DASH)":"(https?://[^"]+)"`)
)

// ParsePageHTML извлекает видеообзор товара со страницы eBay.
func ParsePageHTML(htmlDoc, id, pageURL string) (*model.VideoInfo, error) {
	sm := reEbayStream.FindStringSubmatch(htmlDoc)
	if sm == nil {
		return nil, fmt.Errorf("видео eBay %s не найдено", id)
	}
	title := "eBay " + id
	if tm := reEbayTitle.FindStringSubmatch(htmlDoc); tm != nil {
		title = tm[1]
	}
	thumb := ""
	if im := reEbayThumb.FindStringSubmatch(htmlDoc); im != nil {
		thumb = im[1]
	}
	return &model.VideoInfo{
		ID:         id,
		Title:      title,
		Thumbnail:  thumb,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "ebay",
		Formats: []model.Format{{
			ID:       "ebay-hls",
			URL:      sm[1],
			Ext:      "m3u8",
			Protocol: "m3u8_native",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		}},
	}, nil
}
