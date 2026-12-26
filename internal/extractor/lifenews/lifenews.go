// Package lifenews — экстрактор Life.ru life.ru (1-to-1 аналог yt_dlp/extractor/lifenews.py).
package lifenews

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

func (e *Extractor) Name() string { return "lifenews" }

func (e *Extractor) Domains() []string {
	return []string{"life.ru", "www.life.ru", "lifenews.ru"}
}

var reLifeID = regexp.MustCompile(`/p/(\d+)|/t/[^/]+/(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reLifeID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "lifenews"
	if m := reLifeID.FindStringSubmatch(u.Path); m != nil {
		if m[1] != "" {
			id = m[1]
		} else {
			id = m[2]
		}
	}
	apiURL := "https://api.corr.life/public/posts/" + url.PathEscape(id)
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("Life.ru API: %w", err)
	}
	return ParsePostJSON(raw, id, u.String())
}

type lifePost struct {
	Data struct {
		ID       string  `json:"id"`
		Title    string  `json:"title"`
		Subtitle string  `json:"subtitle"`
		Duration float64 `json:"duration"`
		Cover    string  `json:"cover"`
		VideoURL string  `json:"videoUrl"`
	} `json:"data"`
}

// ParsePostJSON разбирает JSON публикации с видео Life.ru.
func ParsePostJSON(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	var p lifePost
	if err := json.Unmarshal(data, &p); err != nil {
		return nil, fmt.Errorf("разбор JSON Life.ru: %w", err)
	}
	d := p.Data
	if d.VideoURL == "" {
		return nil, fmt.Errorf("поток Life.ru %s не найден", id)
	}
	if d.ID != "" {
		id = d.ID
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       d.Title,
		Description: d.Subtitle,
		Duration:    d.Duration,
		Thumbnail:   d.Cover,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "lifenews",
		Formats: []model.Format{{
			ID:       "life-mp4",
			URL:      d.VideoURL,
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		}},
	}, nil
}
