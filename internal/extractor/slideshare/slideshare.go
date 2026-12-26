// Package slideshare — экстрактор SlideShare slideshare.net (1-to-1 аналог yt_dlp/extractor/slideshare.py).
package slideshare

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"regexp"

	"github.com/godl/godl/internal/extractor"
	"github.com/godl/godl/internal/model"
)

func init() { extractor.Register(&Extractor{}) }

type Extractor struct{}

func (e *Extractor) Name() string { return "slideshare" }

func (e *Extractor) Domains() []string {
	return []string{"slideshare.net", "www.slideshare.net"}
}

var (
	reSlideSharePath = regexp.MustCompile(`^/[^/]+/[^/]+`)
	reSlideShareDoc  = regexp.MustCompile(`(?s)\$\.extend\(slideshare_object,\s*(\{.*?\})\);`)
)

func (e *Extractor) Accept(u *url.URL) bool {
	return reSlideSharePath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	raw, err := opts.Client.GetContext(ctx, u.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("SlideShare HTML: %w", err)
	}
	m := reSlideShareDoc.FindSubmatch(raw)
	if m == nil {
		return nil, fmt.Errorf("объект slideshare_object не найден на %s", u)
	}
	return ParseSlideShareJSON(m[1], "slideshare", u.String())
}

type slideShareDoc struct {
	SlideshowID string `json:"slideshow_id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Author      string `json:"author"`
	Thumbnail   string `json:"thumbnail"`
	VideoURL    string `json:"video_url"`
	Bucket      string `json:"bucket"`
}

// ParseSlideShareJSON разбирает JSON slideshare_object.
func ParseSlideShareJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var doc slideShareDoc
	if err := json.Unmarshal(data, &doc); err != nil {
		return nil, fmt.Errorf("разбор JSON SlideShare: %w", err)
	}
	id := doc.SlideshowID
	if id == "" {
		id = fallbackID
	}
	uploader := doc.Author
	if uploader == "" {
		uploader = "SlideShare"
	}
	info := &model.VideoInfo{
		ID:          id,
		Title:       doc.Title,
		Description: doc.Description,
		Thumbnail:   doc.Thumbnail,
		Uploader:    uploader,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "slideshare",
	}
	if doc.VideoURL != "" {
		info.Formats = append(info.Formats, model.Format{
			ID: "video", URL: doc.VideoURL,
			Ext: "mp4", Protocol: "https", HasVideo: true, HasAudio: true, Quality: 10720,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("видео SlideShare %s не найдено", id)
	}
	return info, nil
}
