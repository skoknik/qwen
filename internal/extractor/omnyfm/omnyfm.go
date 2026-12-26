// Package omnyfm — экстрактор Omny.fm omny.fm (1-to-1 аналог yt_dlp/extractor/omnyfm.py).
package omnyfm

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

func (e *Extractor) Name() string { return "omnyfm" }

func (e *Extractor) Domains() []string {
	return []string{"omny.fm", "www.omny.fm"}
}

var reOmnyPath = regexp.MustCompile(`/shows/([^/]+)/([^/?#]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reOmnyPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reOmnyPath.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь show/clip Omny.fm из %s", u)
	}
	id := m[2]
	apiURL := "https://omny.fm/shows/" + url.PathEscape(m[1]) + "/" + url.PathEscape(m[2]) + "/embed?format=json"
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("Omny.fm API: %w", err)
	}
	return ParseClipJSON(raw, id, u.String())
}

type omnyClip struct {
	ID              string  `json:"Id"`
	Title           string  `json:"Title"`
	Description     string  `json:"Description"`
	DurationSeconds float64 `json:"DurationSeconds"`
	ImageURL        string  `json:"ImageUrl"`
	AudioURL        string  `json:"AudioUrl"`
}

// ParseClipJSON разбирает JSON клипа Omny.fm.
func ParseClipJSON(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	var c omnyClip
	if err := json.Unmarshal(data, &c); err != nil {
		return nil, fmt.Errorf("разбор JSON Omny.fm: %w", err)
	}
	if c.AudioURL == "" {
		return nil, fmt.Errorf("аудиопоток Omny.fm %s не найден", id)
	}
	if c.ID != "" {
		id = c.ID
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       c.Title,
		Description: c.Description,
		Duration:    c.DurationSeconds,
		Thumbnail:   c.ImageURL,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "omnyfm",
		Formats: []model.Format{{
			ID:       "omny-mp3",
			URL:      c.AudioURL,
			Ext:      "mp3",
			Protocol: "https",
			HasVideo: false,
			HasAudio: true,
			Quality:  128,
		}},
	}, nil
}
