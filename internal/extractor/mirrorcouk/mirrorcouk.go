// Package mirrorcouk — экстрактор Daily Mirror mirror.co.uk (1-to-1 аналог yt_dlp/extractor/mirrorcouk.py).
package mirrorcouk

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

func (e *Extractor) Name() string { return "mirrorcouk" }

func (e *Extractor) Domains() []string {
	return []string{"mirror.co.uk", "www.mirror.co.uk"}
}

var reMirrorID = regexp.MustCompile(`-(\d{6,})(?:$|[/?#])`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reMirrorID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "mirror"
	if m := reMirrorID.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	htmlDoc, err := extractor.DownloadWebpage(ctx, u.String(), opts, nil)
	if err != nil {
		return nil, fmt.Errorf("Mirror: %w", err)
	}
	return ParsePageHTML(htmlDoc, id, u.String())
}

var reMirrorConfig = regexp.MustCompile(`data-video-config='(\{.*?\})'|data-video-config="(\{.*?\})"`)

type mirrorVideo struct {
	ID          string  `json:"id"`
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	Poster      string  `json:"poster"`
	Src         string  `json:"src"`
}

// ParsePageHTML разбирает конфигурацию видеоплеера Daily Mirror.
func ParsePageHTML(htmlDoc, id, pageURL string) (*model.VideoInfo, error) {
	m := reMirrorConfig.FindStringSubmatch(htmlDoc)
	if m == nil {
		return nil, fmt.Errorf("конфигурация видео Mirror %s не найдена", id)
	}
	raw := m[1]
	if raw == "" {
		raw = strings.ReplaceAll(m[2], "&quot;", `"`)
	}
	var mv mirrorVideo
	if err := json.Unmarshal([]byte(raw), &mv); err != nil {
		return nil, fmt.Errorf("разбор JSON Mirror: %w", err)
	}
	if mv.Src == "" {
		return nil, fmt.Errorf("поток Mirror %s не найден", id)
	}
	if mv.ID != "" {
		id = mv.ID
	}
	proto := "https"
	if strings.Contains(mv.Src, ".m3u8") {
		proto = "m3u8"
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       mv.Title,
		Description: mv.Description,
		Duration:    mv.Duration,
		Thumbnail:   mv.Poster,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "mirrorcouk",
		Formats: []model.Format{{
			ID:       "mirror-" + proto,
			URL:      mv.Src,
			Ext:      "mp4",
			Protocol: proto,
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		}},
	}, nil
}
