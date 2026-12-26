// Package tubetugraz — экстрактор TU Graz Tube (Технический университет Граца) tube.tugraz.at (1-to-1 аналог yt_dlp/extractor/tubetugraz.py).
package tubetugraz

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

func (e *Extractor) Name() string { return "tubetugraz" }

func (e *Extractor) Domains() []string {
	return []string{"tube.tugraz.at"}
}

var reTUGPath = regexp.MustCompile(`/paella/ui/watch\.html`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reTUGPath.MatchString(u.Path) && u.Query().Get("id") != ""
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := u.Query().Get("id")
	if id == "" {
		id = "tubetugraz"
	}
	apiURL := fmt.Sprintf("https://tube.tugraz.at/search/episode.json?id=%s", url.QueryEscape(id))
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("TubeTUGraz: %w", err)
	}
	return ParseEpisodeJSON(raw, id, u.String())
}

type tugEpisode struct {
	Title       string  `json:"title"`
	Presenter   string  `json:"presenter"`
	Duration    float64 `json:"duration"`
	Tracks      []struct {
		URL  string `json:"url"`
		Type string `json:"type"`
	} `json:"tracks"`
}

// ParseEpisodeJSON разбирает JSON-метаданные лекции TU Graz Tube.
func ParseEpisodeJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var v tugEpisode
	if err := json.Unmarshal([]byte(raw), &v); err != nil {
		return nil, fmt.Errorf("разбор JSON TubeTUGraz: %w", err)
	}
	var formats []model.Format
	for i, tr := range v.Tracks {
		if tr.URL == "" {
			continue
		}
		formats = append(formats, model.Format{
			ID:       fmt.Sprintf("tugraz-%d", i),
			URL:      tr.URL,
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		})
	}
	if len(formats) == 0 {
		return nil, fmt.Errorf("потоки TubeTUGraz %s не найдены", id)
	}
	title := v.Title
	if title == "" {
		title = "TU Graz Tube " + id
	}
	return &model.VideoInfo{
		ID:         id,
		Title:      title,
		Uploader:   v.Presenter,
		Duration:   v.Duration,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "tubetugraz",
		Formats:    formats,
	}, nil
}
