// Package vidlii — экстрактор VidLii vidlii.com (1-to-1 аналог yt_dlp/extractor/vidlii.py).
package vidlii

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

func (e *Extractor) Name() string { return "vidlii" }

func (e *Extractor) Domains() []string {
	return []string{"vidlii.com", "www.vidlii.com"}
}

var reVidLiiID = regexp.MustCompile(`^[a-zA-Z0-9_-]{11}$`)

func (e *Extractor) Accept(u *url.URL) bool {
	if u.Path == "/watch" && reVidLiiID.MatchString(u.Query().Get("v")) {
		return true
	}
	return u.Path == "/embed" && reVidLiiID.MatchString(u.Query().Get("v"))
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := u.Query().Get("v")
	if !reVidLiiID.MatchString(id) {
		return nil, fmt.Errorf("не удалось извлечь ID VidLii из %s", u)
	}
	htmlDoc, err := extractor.DownloadWebpage(ctx, "https://www.vidlii.com/watch?v="+id, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("VidLii page: %w", err)
	}
	return ParseWatchHTML(htmlDoc, id, u.String())
}

var (
	reVidLiiSrc = regexp.MustCompile(`src\s*:\s*["'](https?://[^"']+\.(?:mp4|webm)[^"']*)["']`)
	reVidLiiHD  = regexp.MustCompile(`hd\s*:\s*["'](https?://[^"']+\.(?:mp4|webm)[^"']*)["']`)
)

// ParseWatchHTML извлекает SD/HD потоки и метаданные со страницы VidLii.
func ParseWatchHTML(htmlDoc, id, pageURL string) (*model.VideoInfo, error) {
	title := extractor.OGSearchTitle(htmlDoc)
	if title == "" {
		title = "VidLii " + id
	}
	info := &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: extractor.OGSearchDescription(htmlDoc),
		Thumbnail:   extractor.OGSearchThumbnail(htmlDoc),
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "vidlii",
	}
	if m := reVidLiiSrc.FindStringSubmatch(htmlDoc); m != nil {
		info.Formats = append(info.Formats, model.Format{
			ID:       "sd",
			URL:      m[1],
			Ext:      "mp4",
			Protocol: "https",
			Height:   360,
			HasVideo: true,
			HasAudio: true,
			Quality:  10360,
		})
	}
	if m := reVidLiiHD.FindStringSubmatch(htmlDoc); m != nil {
		info.Formats = append(info.Formats, model.Format{
			ID:       "hd",
			URL:      m[1],
			Ext:      "mp4",
			Protocol: "https",
			Height:   720,
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки VidLii %s не найдены", id)
	}
	return info, nil
}
