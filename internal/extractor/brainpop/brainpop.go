// Package brainpop — экстрактор образовательных видео BrainPOP brainpop.com (1-to-1 аналог yt_dlp/extractor/brainpop.py).
package brainpop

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

func (e *Extractor) Name() string { return "brainpop" }

func (e *Extractor) Domains() []string {
	return []string{"brainpop.com", "www.brainpop.com", "jr.brainpop.com", "ell.brainpop.com"}
}

var reBPPath = regexp.MustCompile(`^/[^/]+/[^/]+/([^/?#]+)/?`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reBPPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reBPPath.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь тему BrainPOP из %s", u)
	}
	apiURL := "https://www.brainpop.com/api/v1/movies/" + url.PathEscape(m[1])
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("BrainPOP API: %w", err)
	}
	return ParseMovieJSON(raw, m[1], u.String())
}

type bpMovie struct {
	ID          string  `json:"id"`
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	Thumbnail   string  `json:"thumbnail"`
	MovieURL    string  `json:"movie_url"`
	CaptionsURL string  `json:"captions_url"`
}

// ParseMovieJSON разбирает JSON образовательного ролика BrainPOP.
func ParseMovieJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var mv bpMovie
	if err := json.Unmarshal(data, &mv); err != nil {
		return nil, fmt.Errorf("разбор JSON BrainPOP: %w", err)
	}
	id := mv.ID
	if id == "" {
		id = fallbackID
	}
	if mv.MovieURL == "" {
		return nil, fmt.Errorf("видео BrainPOP %s не найдено", id)
	}
	info := &model.VideoInfo{
		ID:          id,
		Title:       mv.Title,
		Description: mv.Description,
		Duration:    mv.Duration,
		Thumbnail:   mv.Thumbnail,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "brainpop",
		Formats: []model.Format{{
			ID: "mp4", URL: mv.MovieURL,
			Ext: "mp4", Protocol: "https", HasVideo: true, HasAudio: true, Quality: 10720,
		}},
	}
	if mv.CaptionsURL != "" {
		info.Subtitles = append(info.Subtitles, model.Subtitle{Lang: "en", URL: mv.CaptionsURL, Ext: "vtt"})
	}
	return info, nil
}
