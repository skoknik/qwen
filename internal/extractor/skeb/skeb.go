// Package skeb — экстрактор Skeb skeb.jp (1-to-1 аналог yt_dlp/extractor/skeb.py).
package skeb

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

func (e *Extractor) Name() string { return "skeb" }

func (e *Extractor) Domains() []string {
	return []string{"skeb.jp", "www.skeb.jp"}
}

var reSkebWork = regexp.MustCompile(`/@([^/]+)/works/(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reSkebWork.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	user, id := "creator", "skeb"
	if m := reSkebWork.FindStringSubmatch(u.Path); m != nil {
		user, id = m[1], m[2]
	}
	apiURL := fmt.Sprintf("https://skeb.jp/api/users/%s/works/%s", url.PathEscape(user), url.PathEscape(id))
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("Skeb: %w", err)
	}
	return ParseWorkJSON(raw, id, user, u.String())
}

type skebWork struct {
	Body     string `json:"body"`
	Previews []struct {
		URL         string `json:"url"`
		Information struct {
			Width      int     `json:"width"`
			Height     int     `json:"height"`
			Duration   float64 `json:"duration"`
			Extension  string  `json:"extension"`
			IsVideo    bool    `json:"is_video"`
			IsAudio    bool    `json:"is_audio"`
		} `json:"information"`
	} `json:"previews"`
}

// ParseWorkJSON разбирает JSON-ответ API Skeb для видео- и аудиоработ.
func ParseWorkJSON(raw, id, uploader, pageURL string) (*model.VideoInfo, error) {
	var w skebWork
	if err := json.Unmarshal([]byte(raw), &w); err != nil {
		return nil, fmt.Errorf("разбор JSON Skeb: %w", err)
	}
	var formats []model.Format
	var dur float64
	for i, p := range w.Previews {
		if strings.TrimSpace(p.URL) == "" {
			continue
		}
		ext := strings.ToLower(strings.TrimSpace(p.Information.Extension))
		if ext == "" {
			ext = "mp4"
		}
		if p.Information.Duration > dur {
			dur = p.Information.Duration
		}
		formats = append(formats, model.Format{
			ID:       fmt.Sprintf("skeb-%d", i+1),
			URL:      p.URL,
			Ext:      ext,
			Width:    p.Information.Width,
			Height:   p.Information.Height,
			Protocol: "https",
			HasVideo: p.Information.IsVideo || ext == "mp4" || ext == "webm",
			HasAudio: p.Information.IsAudio || ext == "mp3" || ext == "wav" || ext == "mp4",
			Quality:  10720 - i*50,
		})
	}
	if len(formats) == 0 {
		return nil, fmt.Errorf("медиафайлы Skeb %s не найдены", id)
	}
	title := strings.TrimSpace(w.Body)
	if title == "" {
		title = fmt.Sprintf("Skeb @%s #%s", uploader, id)
	}
	return &model.VideoInfo{
		ID:         id,
		Title:      title,
		Uploader:   uploader,
		Duration:   dur,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "skeb",
		Formats:    formats,
	}, nil
}
