// Package huffpost — экстрактор HuffPost huffpost.com (1-to-1 аналог yt_dlp/extractor/huffpost.py).
package huffpost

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

func (e *Extractor) Name() string { return "huffpost" }

func (e *Extractor) Domains() []string {
	return []string{"huffpost.com", "www.huffpost.com", "huffingtonpost.com", "www.huffingtonpost.com"}
}

var reHuffPostID = regexp.MustCompile(`/entry/[^/?#]*?_([a-f0-9]{24})|/video/([a-zA-Z0-9_-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reHuffPostID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "huffpost"
	if m := reHuffPostID.FindStringSubmatch(u.Path); m != nil {
		if m[1] != "" {
			id = m[1]
		} else {
			id = m[2]
		}
	}
	htmlDoc, err := extractor.DownloadWebpage(ctx, u.String(), opts, nil)
	if err != nil {
		return nil, fmt.Errorf("HuffPost: %w", err)
	}
	return ParsePageHTML(htmlDoc, id, u.String())
}

var reHuffPostJSON = regexp.MustCompile(`(?s)<script[^>]+type="application/ld\+json"[^>]*>(\{.*?"VideoObject".*?\})</script>`)

type huffPostLD struct {
	Name         string `json:"name"`
	Description  string `json:"description"`
	ThumbnailURL string `json:"thumbnailUrl"`
	ContentURL   string `json:"contentUrl"`
	EmbedURL     string `json:"embedUrl"`
}

// ParsePageHTML разбирает JSON-LD VideoObject страницы HuffPost.
func ParsePageHTML(htmlDoc, id, pageURL string) (*model.VideoInfo, error) {
	m := reHuffPostJSON.FindStringSubmatch(htmlDoc)
	if m == nil {
		return nil, fmt.Errorf("видео HuffPost %s не найдено", id)
	}
	var ld huffPostLD
	if err := json.Unmarshal([]byte(m[1]), &ld); err != nil {
		return nil, fmt.Errorf("разбор JSON-LD HuffPost: %w", err)
	}
	streamURL := ld.ContentURL
	if streamURL == "" {
		streamURL = ld.EmbedURL
	}
	if streamURL == "" {
		return nil, fmt.Errorf("поток HuffPost %s не найден", id)
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       ld.Name,
		Description: ld.Description,
		Thumbnail:   ld.ThumbnailURL,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "huffpost",
		Formats: []model.Format{{
			ID:       "huffpost-video",
			URL:      streamURL,
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		}},
	}, nil
}
