// Package damtomo — экстрактор DAM★Tomo (Япония, караоке-видео) clubdam.com (1-to-1 аналог yt_dlp/extractor/damtomo.py).
package damtomo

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

func (e *Extractor) Name() string { return "damtomo" }

func (e *Extractor) Domains() []string {
	return []string{"clubdam.com", "www.clubdam.com"}
}

var reDamtomoPath = regexp.MustCompile(`/app/damtomo/karaoke(?:Movie|Record)/StreamingDkm\.do`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reDamtomoPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := u.Query().Get("karaokeMovieId")
	if id == "" {
		id = u.Query().Get("karaokeRecordId")
	}
	if id == "" {
		id = "damtomo"
	}
	htmlDoc, err := extractor.DownloadWebpage(ctx, u.String(), opts, nil)
	if err != nil {
		return nil, fmt.Errorf("Damtomo: %w", err)
	}
	return ParsePageHTML(htmlDoc, id, u.String())
}

var (
	reDamTitle  = regexp.MustCompile(`<meta[^>]+property="og:title"[^>]+content="([^"]+)"`)
	reDamStream = regexp.MustCompile(`(https?://[^"'\s]+\.(?:m3u8|mp4)[^"'\s]*)`)
)

// ParsePageHTML извлекает поток караоке-записи со страницы clubdam.com.
func ParsePageHTML(htmlDoc, id, pageURL string) (*model.VideoInfo, error) {
	sm := reDamStream.FindStringSubmatch(htmlDoc)
	if sm == nil {
		return nil, fmt.Errorf("поток Damtomo %s не найден", id)
	}
	title := "DAM★Tomo " + id
	if tm := reDamTitle.FindStringSubmatch(htmlDoc); tm != nil {
		title = tm[1]
	}
	return &model.VideoInfo{
		ID:         id,
		Title:      title,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "damtomo",
		Formats: []model.Format{{
			ID:       "damtomo-hls",
			URL:      sm[1],
			Ext:      "m3u8",
			Protocol: "m3u8_native",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		}},
	}, nil
}
