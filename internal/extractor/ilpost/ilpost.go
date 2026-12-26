// Package ilpost — экстрактор Il Post ilpost.it (1-to-1 аналог yt_dlp/extractor/ilpost.py).
package ilpost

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

func (e *Extractor) Name() string { return "ilpost" }

func (e *Extractor) Domains() []string {
	return []string{"ilpost.it", "www.ilpost.it"}
}

var reIlPostPath = regexp.MustCompile(`/episodes/([^/?#]+)|/podcasts/[^/]+/([^/?#]+)`)
var reIlPostJSON = regexp.MustCompile(`id=["']__NEXT_DATA__["'][^>]*>(\{.*?\})</script>`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reIlPostPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reIlPostPath.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь slug Il Post из %s", u)
	}
	slug := m[1]
	if slug == "" {
		slug = m[2]
	}
	page, err := opts.Client.GetContext(ctx, u.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("загрузка Il Post: %w", err)
	}
	jm := reIlPostJSON.FindSubmatch(page)
	if jm == nil {
		return nil, fmt.Errorf("метаданные эпизода Il Post %s не найдены", slug)
	}
	return ParseEpisodeJSON(jm[1], slug, u.String())
}

type ilpostData struct {
	Props struct {
		PageProps struct {
			Episode struct {
				ID          json.Number `json:"id"`
				Title       string      `json:"title"`
				Description string      `json:"summary"`
				Duration    float64     `json:"milliseconds"`
				AudioURL    string      `json:"episode_raw_url"`
				Image       string      `json:"image"`
			} `json:"episode"`
		} `json:"pageProps"`
	} `json:"props"`
}

// ParseEpisodeJSON разбирает __NEXT_DATA__ JSON эпизода Il Post.
func ParseEpisodeJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var d ilpostData
	if err := json.Unmarshal(data, &d); err != nil {
		return nil, fmt.Errorf("разбор JSON Il Post: %w", err)
	}
	ep := d.Props.PageProps.Episode
	id := ep.ID.String()
	if id == "" {
		id = fallbackID
	}
	if ep.AudioURL == "" {
		return nil, fmt.Errorf("аудиопоток Il Post %s не найден", id)
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       ep.Title,
		Description: ep.Description,
		Duration:    ep.Duration / 1000.0,
		Thumbnail:   ep.Image,
		Uploader:    "Il Post",
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "ilpost",
		Formats: []model.Format{{
			ID:       "mp3",
			URL:      ep.AudioURL,
			Ext:      "mp3",
			Protocol: "https",
			HasVideo: false,
			HasAudio: true,
			Quality:  192,
		}},
	}, nil
}
