// Package filmweb — экстрактор Filmweb (Польша) filmweb.pl (1-to-1 аналог yt_dlp/extractor/filmweb.py).
package filmweb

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

func (e *Extractor) Name() string { return "filmweb" }

func (e *Extractor) Domains() []string {
	return []string{"filmweb.pl", "www.filmweb.pl"}
}

var reFilmwebID = regexp.MustCompile(`/video/[^/]+/[^/]+-(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reFilmwebID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reFilmwebID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID Filmweb из %s", u)
	}
	apiURL := "https://www.filmweb.pl/api/v1/video/" + m[1]
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("Filmweb API: %w", err)
	}
	return ParseVideoJSON(raw, m[1], u.String())
}

type filmwebVideo struct {
	ID          int     `json:"id"`
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	Poster      string  `json:"poster"`
	Sources     []struct {
		Resolution string `json:"resolution"`
		Path       string `json:"path"`
	} `json:"sources"`
}

// ParseVideoJSON разбирает JSON видео Filmweb API.
func ParseVideoJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var v filmwebVideo
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, fmt.Errorf("разбор JSON Filmweb: %w", err)
	}
	id := fallbackID
	if v.ID > 0 {
		id = fmt.Sprintf("%d", v.ID)
	}
	info := &model.VideoInfo{
		ID:          id,
		Title:       v.Title,
		Description: v.Description,
		Duration:    v.Duration,
		Thumbnail:   v.Poster,
		Uploader:    "Filmweb",
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "filmweb",
	}
	for i, s := range v.Sources {
		if s.Path == "" {
			continue
		}
		fid := s.Resolution
		if fid == "" {
			fid = fmt.Sprintf("src-%d", i)
		}
		info.Formats = append(info.Formats, model.Format{
			ID: fid, URL: s.Path,
			Ext: "mp4", Protocol: "https", HasVideo: true, HasAudio: true, Quality: 10800,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки Filmweb %s не найдены", id)
	}
	return info, nil
}
