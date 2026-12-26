// Package newspicks — экстрактор NewsPicks (Япония) newspicks.com (1-to-1 аналог yt_dlp/extractor/newspicks.py).
package newspicks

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

func (e *Extractor) Name() string { return "newspicks" }

func (e *Extractor) Domains() []string {
	return []string{"newspicks.com", "www.newspicks.com"}
}

var reNPPath = regexp.MustCompile(`/movie-series/(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reNPPath.MatchString(u.Path) || u.Query().Get("movieId") != ""
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := u.Query().Get("movieId")
	if id == "" {
		if m := reNPPath.FindStringSubmatch(u.Path); m != nil {
			id = m[1]
		} else {
			id = "newspicks"
		}
	}
	apiURL := fmt.Sprintf("https://newspicks.com/api/movies/%s", url.PathEscape(id))
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("NewsPicks: %w", err)
	}
	return ParseVideoJSON(raw, id, u.String())
}

type npMovie struct {
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	Thumbnail   string  `json:"thumbnail"`
	HLSURL      string  `json:"hlsUrl"`
}

// ParseVideoJSON разбирает JSON-метаданные NewsPicks.
func ParseVideoJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var v npMovie
	if err := json.Unmarshal([]byte(raw), &v); err != nil {
		return nil, fmt.Errorf("разбор JSON NewsPicks: %w", err)
	}
	if v.HLSURL == "" {
		return nil, fmt.Errorf("потоки NewsPicks %s не найдены", id)
	}
	title := v.Title
	if title == "" {
		title = "NewsPicks " + id
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: v.Description,
		Duration:    v.Duration,
		Thumbnail:   v.Thumbnail,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "newspicks",
		Formats: []model.Format{
			{
				ID:       "np-hls",
				URL:      v.HLSURL,
				Ext:      "m3u8",
				Protocol: "m3u8_native",
				HasVideo: true,
				HasAudio: true,
				Quality:  11080,
			},
		},
	}, nil
}
