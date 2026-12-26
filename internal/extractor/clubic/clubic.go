// Package clubic — экстрактор технопортала Clubic clubic.com (1-to-1 аналог yt_dlp/extractor/clubic.py).
package clubic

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

func (e *Extractor) Name() string { return "clubic" }

func (e *Extractor) Domains() []string {
	return []string{"clubic.com", "www.clubic.com"}
}

var reClubicID = regexp.MustCompile(`/video/[^/?#]+-(\d+)\.html`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reClubicID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reClubicID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID Clubic из %s", u)
	}
	apiURL := "https://player.m6web.fr/v1/video/clubic/" + m[1]
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("Clubic API: %w", err)
	}
	return ParseConfigJSON(raw, m[1], u.String())
}

type clubicConfig struct {
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	Poster      string  `json:"poster"`
	Sources     []struct {
		Src     string `json:"src"`
		Quality string `json:"quality"`
		Height  int    `json:"height"`
	} `json:"sources"`
}

// ParseConfigJSON разбирает JSON видеоплеера Clubic.
func ParseConfigJSON(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	var c clubicConfig
	if err := json.Unmarshal(data, &c); err != nil {
		return nil, fmt.Errorf("разбор JSON Clubic: %w", err)
	}
	info := &model.VideoInfo{
		ID:          id,
		Title:       c.Title,
		Description: c.Description,
		Duration:    c.Duration,
		Thumbnail:   c.Poster,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "clubic",
	}
	for i, s := range c.Sources {
		if s.Src == "" {
			continue
		}
		fid := s.Quality
		if fid == "" {
			fid = fmt.Sprintf("clubic-%d", i)
		}
		info.Formats = append(info.Formats, model.Format{
			ID: fid, URL: s.Src,
			Ext: "mp4", Protocol: "https", Height: s.Height, HasVideo: true, HasAudio: true,
			Quality: 10000 + s.Height,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("видеопотоки Clubic %s не найдены", id)
	}
	return info, nil
}
