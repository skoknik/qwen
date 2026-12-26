// Package radiokapital — экстрактор Radio Kapitał radiokapital.pl (1-to-1 аналог yt_dlp/extractor/radiokapital.py).
package radiokapital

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

func (e *Extractor) Name() string { return "radiokapital" }

func (e *Extractor) Domains() []string {
	return []string{"radiokapital.pl", "www.radiokapital.pl"}
}

var reShowPath = regexp.MustCompile(`/shows/([a-z0-9-]+)/([a-z0-9-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reShowPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	show, ep := "radiokapital", "ep"
	if m := reShowPath.FindStringSubmatch(u.Path); m != nil {
		show, ep = m[1], m[2]
	}
	apiURL := fmt.Sprintf("https://radiokapital.pl/api/shows/%s/%s", url.PathEscape(show), url.PathEscape(ep))
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("RadioKapital: %w", err)
	}
	return ParseEpisodeJSON(raw, ep, u.String())
}

type rkEpisode struct {
	ID          string  `json:"id"`
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Host        string  `json:"host"`
	Duration    float64 `json:"duration"`
	Thumbnail   string  `json:"thumbnail"`
	AudioURL    string  `json:"audio_url"`
}

// ParseEpisodeJSON разбирает JSON-метаданные радиопередачи Radio Kapitał.
func ParseEpisodeJSON(raw, slug, pageURL string) (*model.VideoInfo, error) {
	var ep rkEpisode
	if err := json.Unmarshal([]byte(raw), &ep); err != nil {
		return nil, fmt.Errorf("разбор JSON RadioKapital: %w", err)
	}
	id := slug
	if ep.ID != "" {
		id = ep.ID
	}
	if ep.AudioURL == "" {
		return nil, fmt.Errorf("аудиопоток RadioKapital %s не найден", id)
	}
	title := ep.Title
	if title == "" {
		title = "Radio Kapitał " + id
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: ep.Description,
		Uploader:    ep.Host,
		Duration:    ep.Duration,
		Thumbnail:   ep.Thumbnail,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "radiokapital",
		Formats: []model.Format{{
			ID:       "rk-mp3",
			URL:      ep.AudioURL,
			Ext:      "mp3",
			Protocol: "https",
			HasAudio: true,
			Quality:  10192,
		}},
	}, nil
}
