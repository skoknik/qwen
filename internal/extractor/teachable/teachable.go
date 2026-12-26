// Package teachable — экстрактор Teachable teachable.com (1-to-1 аналог yt_dlp/extractor/teachable.py).
package teachable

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

func (e *Extractor) Name() string { return "teachable" }

func (e *Extractor) Domains() []string {
	return []string{"teachable.com", "sso.teachable.com"}
}

var reTeachableLecture = regexp.MustCompile(`/courses/[^/]+/lectures/(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reTeachableLecture.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reTeachableLecture.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID лекции Teachable из %s", u)
	}
	id := m[1]
	htmlDoc, err := extractor.DownloadWebpage(ctx, u.String(), opts, nil)
	if err != nil {
		return nil, fmt.Errorf("Teachable page: %w", err)
	}
	return ParseLectureHTML(htmlDoc, id, u.String())
}

var (
	reTeachableWistia = regexp.MustCompile(`wistia_async_([a-z0-9]{10})|fast\.wistia\.com/embed/medias/([a-z0-9]{10})`)
	reTeachableHLS    = regexp.MustCompile(`["'](https?://[^"']+\.(?:m3u8|mp4)[^"']*)["']`)
)

// ParseLectureHTML извлекает видео Wistia или прямой поток со страницы лекции Teachable.
func ParseLectureHTML(htmlDoc, id, pageURL string) (*model.VideoInfo, error) {
	title := extractor.OGSearchTitle(htmlDoc)
	if title == "" {
		title = "Teachable Lecture " + id
	}
	info := &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: extractor.OGSearchDescription(htmlDoc),
		Thumbnail:   extractor.OGSearchThumbnail(htmlDoc),
		Uploader:    "Teachable",
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "teachable",
	}
	if m := reTeachableHLS.FindStringSubmatch(htmlDoc); m != nil {
		proto := "https"
		if regexp.MustCompile(`\.m3u8`).MatchString(m[1]) {
			proto = "m3u8"
		}
		info.Formats = append(info.Formats, model.Format{
			ID:       proto,
			URL:      m[1],
			Ext:      "mp4",
			Protocol: proto,
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	} else if m := reTeachableWistia.FindStringSubmatch(htmlDoc); m != nil {
		wid := m[1]
		if wid == "" {
			wid = m[2]
		}
		info.Formats = append(info.Formats, model.Format{
			ID:       "wistia",
			URL:      "https://fast.wistia.com/embed/medias/" + wid + ".json",
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("видео лекции Teachable %s не найдено", id)
	}
	return info, nil
}
