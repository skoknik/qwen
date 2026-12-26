// Package freesound — экстрактор Freesound.org (1-to-1 аналог yt_dlp/extractor/freesound.py).
package freesound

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

func (e *Extractor) Name() string { return "freesound" }

func (e *Extractor) Domains() []string {
	return []string{"freesound.org", "www.freesound.org"}
}

var reFreesoundID = regexp.MustCompile(`/people/[^/]+/sounds/(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reFreesoundID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reFreesoundID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID Freesound из %s", u)
	}
	id := m[1]
	htmlDoc, err := extractor.DownloadWebpage(ctx, u.String(), opts, nil)
	if err != nil {
		return nil, fmt.Errorf("Freesound webpage: %w", err)
	}
	return ParseWebpage(htmlDoc, id, u.String())
}

var (
	reFreesoundHQMP3 = regexp.MustCompile(`data-mp3=["']([^"']+)["']`)
	reFreesoundHQOGG = regexp.MustCompile(`data-ogg=["']([^"']+)["']`)
	reFreesoundUser  = regexp.MustCompile(`/people/([^/]+)/sounds/\d+`)
)

// ParseWebpage извлекает метаданные и превью MP3/OGG со страницы freesound.org.
func ParseWebpage(htmlDoc, id, pageURL string) (*model.VideoInfo, error) {
	uploader := ""
	if m := reFreesoundUser.FindStringSubmatch(pageURL); m != nil {
		uploader = m[1]
	}
	info := &model.VideoInfo{
		ID:          id,
		Title:       extractor.OGSearchTitle(htmlDoc),
		Description: extractor.OGSearchDescription(htmlDoc),
		Uploader:    uploader,
		Thumbnail:   extractor.OGSearchThumbnail(htmlDoc),
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "freesound",
	}
	if m := reFreesoundHQOGG.FindStringSubmatch(htmlDoc); m != nil {
		info.Formats = append(info.Formats, model.Format{
			ID:       "freesound-ogg",
			URL:      m[1],
			Ext:      "ogg",
			Protocol: "https",
			HasVideo: false,
			HasAudio: true,
			Quality:  192,
		})
	}
	if m := reFreesoundHQMP3.FindStringSubmatch(htmlDoc); m != nil {
		info.Formats = append(info.Formats, model.Format{
			ID:       "freesound-mp3",
			URL:      m[1],
			Ext:      "mp3",
			Protocol: "https",
			HasVideo: false,
			HasAudio: true,
			Quality:  128,
		})
	}
	if len(info.Formats) == 0 {
		if v := extractor.HTMLSearchMeta(htmlDoc, "og:audio"); v != "" {
			info.Formats = append(info.Formats, model.Format{
				ID:       "freesound-og-audio",
				URL:      v,
				Ext:      "mp3",
				Protocol: "https",
				HasVideo: false,
				HasAudio: true,
				Quality:  128,
			})
		}
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("аудиопотоки Freesound %s не найдены", id)
	}
	return info, nil
}
