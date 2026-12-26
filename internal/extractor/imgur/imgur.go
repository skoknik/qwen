// Package imgur — экстрактор Imgur (1-to-1 аналог yt_dlp/extractor/imgur.py).
package imgur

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

func (e *Extractor) Name() string { return "imgur" }

func (e *Extractor) Domains() []string {
	return []string{"imgur.com", "i.imgur.com"}
}

var reImgurID = regexp.MustCompile(`^/(?:gallery/|a/|t/[^/]+/)?([A-Za-z0-9]{5,10})(?:\.gifv?)?`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reImgurID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reImgurID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID Imgur из %s", u)
	}
	id := m[1]
	body, err := extractor.DownloadWebpage(ctx, "https://imgur.com/"+id, opts, nil)
	if err != nil {
		// Прямой fallback на i.imgur.com/<id>.mp4
		return BuildFallbackInfo(id, u.String()), nil
	}
	return ParseHTML(body, id, u.String()), nil
}

// ParseHTML извлекает видеопоток Imgur из OpenGraph метаданных или i.imgur.com/<id>.mp4.
func ParseHTML(body, id, pageURL string) *model.VideoInfo {
	title := extractor.OGSearchTitle(body)
	if title == "" {
		title = "Imgur " + id
	}
	videoURL := extractor.OGSearchVideoURL(body)
	if videoURL == "" {
		videoURL = "https://i.imgur.com/" + id + ".mp4"
	}
	return &model.VideoInfo{
		ID:         id,
		Title:      title,
		Thumbnail:  extractor.OGSearchThumbnail(body),
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "imgur",
		Formats: []model.Format{{
			ID:       "mp4",
			URL:      videoURL,
			Ext:      "mp4",
			VCodec:   "h264",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
			Label:    "imgur mp4",
		}},
	}
}

// BuildFallbackInfo строит прямой VideoInfo для i.imgur.com/<id>.mp4.
func BuildFallbackInfo(id, pageURL string) *model.VideoInfo {
	return ParseHTML("", id, pageURL)
}
