// Package cinetecamilano — экстрактор Cineteca Milano cinetecamilano.it (1-to-1 аналог yt_dlp/extractor/cinetecamilano.py).
package cinetecamilano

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

func (e *Extractor) Name() string { return "cinetecamilano" }

func (e *Extractor) Domains() []string {
	return []string{"cinetecamilano.it", "www.cinetecamilano.it"}
}

var reCinetecaPath = regexp.MustCompile(`/film/(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reCinetecaPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "cinetecamilano"
	if m := reCinetecaPath.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := fmt.Sprintf("https://www.cinetecamilano.it/api/v1/films/%s", id)
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("CinetecaMilano: %w", err)
	}
	return ParseFilmJSON(raw, id, u.String())
}

type cinetecaFilm struct {
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	Thumbnail   string  `json:"thumbnail"`
	VideoURL    string  `json:"videoUrl"`
}

// ParseFilmJSON разбирает JSON-карточку архивного фильма Cineteca Milano.
func ParseFilmJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var film cinetecaFilm
	if err := json.Unmarshal([]byte(raw), &film); err != nil {
		return nil, fmt.Errorf("разбор JSON CinetecaMilano: %w", err)
	}
	if film.VideoURL == "" {
		return nil, fmt.Errorf("видеопоток CinetecaMilano %s не найден", id)
	}
	title := film.Title
	if title == "" {
		title = "Cineteca Milano " + id
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: film.Description,
		Duration:    film.Duration,
		Thumbnail:   film.Thumbnail,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "cinetecamilano",
		Formats: []model.Format{{
			ID:       "cineteca-stream",
			URL:      film.VideoURL,
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		}},
	}, nil
}
