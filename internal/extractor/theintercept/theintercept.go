// Package theintercept — экстрактор The Intercept (1-to-1 аналог yt_dlp/extractor/theintercept.py).
package theintercept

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

func (e *Extractor) Name() string { return "theintercept" }

func (e *Extractor) Domains() []string {
	return []string{"theintercept.com", "www.theintercept.com"}
}

var reInterceptSlug = regexp.MustCompile(`/\d{4}/\d{2}/\d{2}/([^/?#]+)`)
var reInterceptState = regexp.MustCompile(`initialStoreTree\s*=\s*(\{.*?\});`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reInterceptSlug.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reInterceptSlug.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь slug The Intercept из %s", u)
	}
	page, err := opts.Client.GetContext(ctx, u.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("загрузка The Intercept: %w", err)
	}
	sm := reInterceptState.FindSubmatch(page)
	if sm == nil {
		return nil, fmt.Errorf("данные The Intercept %s не найдены", m[1])
	}
	return ParseStoreJSON(sm[1], m[1], u.String())
}

type interceptStore struct {
	Resources struct {
		Posts map[string]struct {
			ID         json.Number `json:"ID"`
			Title      string      `json:"title"`
			Excerpt    string      `json:"excerpt"`
			VideoURL   string      `json:"video_url"`
			PodcastURL string      `json:"podcast_url"`
			Duration   float64     `json:"duration"`
		} `json:"posts"`
	} `json:"resources"`
}

// ParseStoreJSON разбирает initialStoreTree JSON The Intercept.
func ParseStoreJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var st interceptStore
	if err := json.Unmarshal(data, &st); err != nil {
		return nil, fmt.Errorf("разбор JSON The Intercept: %w", err)
	}
	for _, p := range st.Resources.Posts {
		media := p.VideoURL
		ext := "mp4"
		hasVideo := true
		if media == "" {
			media = p.PodcastURL
			ext = "mp3"
			hasVideo = false
		}
		if media == "" {
			continue
		}
		id := p.ID.String()
		if id == "" {
			id = fallbackID
		}
		return &model.VideoInfo{
			ID:          id,
			Title:       p.Title,
			Description: p.Excerpt,
			Duration:    p.Duration,
			Uploader:    "The Intercept",
			URL:         pageURL,
			WebpageURL:  pageURL,
			Extractor:   "theintercept",
			Formats: []model.Format{{
				ID:       ext,
				URL:      media,
				Ext:      ext,
				Protocol: "https",
				HasVideo: hasVideo,
				HasAudio: true,
				Quality:  10720,
			}},
		}, nil
	}
	return nil, fmt.Errorf("медиапоток The Intercept %s не найден", fallbackID)
}
