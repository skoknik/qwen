// Package photobucket — экстрактор Photobucket photobucket.com (1-to-1 аналог yt_dlp/extractor/photobucket.py).
package photobucket

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"regexp"
	"strings"

	"github.com/godl/godl/internal/extractor"
	"github.com/godl/godl/internal/model"
)

func init() { extractor.Register(&Extractor{}) }

type Extractor struct{}

func (e *Extractor) Name() string { return "photobucket" }

func (e *Extractor) Domains() []string {
	return []string{"photobucket.com", "www.photobucket.com", "media.photobucket.com", "s123.photobucket.com"}
}

var (
	rePhotobucketPath = regexp.MustCompile(`/(?:user/[^/]+/media/|albums/[^/]+/)([^/?#]+)`)
	reMediaDataJSON   = regexp.MustCompile(`Pb\.Data\.Shared\.put\([^,]+,\s*(\{[\s\S]*?\})\s*\);`)
)

func (e *Extractor) Accept(u *url.URL) bool {
	return rePhotobucketPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "photobucket"
	if m := rePhotobucketPath.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	body, err := extractor.DownloadWebpage(ctx, u.String(), opts, nil)
	if err != nil {
		return nil, fmt.Errorf("Photobucket: %w", err)
	}
	if m := reMediaDataJSON.FindStringSubmatch(body); m != nil {
		return ParseMediaJSON(m[1], id, u.String())
	}
	return ParseMediaJSON(body, id, u.String())
}

type pbMedia struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	LinkURL     string `json:"linkUrl"`
	FullsizeURL string `json:"fullsizeUrl"`
	ThumbURL    string `json:"thumbUrl"`
	Username    string `json:"username"`
}

// ParseMediaJSON разбирает JSON-данные видеоролика Photobucket.
func ParseMediaJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var m pbMedia
	if err := json.Unmarshal([]byte(raw), &m); err != nil {
		return nil, fmt.Errorf("разбор JSON Photobucket: %w", err)
	}
	src := strings.TrimSpace(m.FullsizeURL)
	if src == "" {
		src = strings.TrimSpace(m.LinkURL)
	}
	if src == "" {
		return nil, fmt.Errorf("поток Photobucket %s не найден", id)
	}
	title := strings.TrimSpace(m.Title)
	if title == "" {
		title = "Photobucket " + id
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: m.Description,
		Uploader:    m.Username,
		Thumbnail:   m.ThumbURL,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "photobucket",
		Formats: []model.Format{{
			ID:       "photobucket-mp4",
			URL:      src,
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		}},
	}, nil
}
