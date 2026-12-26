// Package filmon — экстрактор FilmOn filmon.com (1-to-1 аналог yt_dlp/extractor/filmon.py).
package filmon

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

func (e *Extractor) Name() string { return "filmon" }

func (e *Extractor) Domains() []string {
	return []string{"filmon.com", "www.filmon.com"}
}

var reFilmOnPath = regexp.MustCompile(`/(?:vod/view|channel|tv)/([a-zA-Z0-9_-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reFilmOnPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "filmon"
	if m := reFilmOnPath.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := fmt.Sprintf("https://www.filmon.com/api-v2/vod/%s", id)
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("FilmOn: %w", err)
	}
	return ParseVODJSON(raw, id, u.String())
}

type filmonVOD struct {
	Response struct {
		Title       string  `json:"title"`
		Description string  `json:"description"`
		Duration    float64 `json:"length"`
		Poster      struct {
			URL string `json:"url"`
		} `json:"poster"`
		Streams map[string]struct {
			URL     string `json:"url"`
			Quality string `json:"quality"`
		} `json:"streams"`
	} `json:"response"`
}

// ParseVODJSON разбирает JSON-ответ VOD API FilmOn.
func ParseVODJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var vod filmonVOD
	if err := json.Unmarshal([]byte(raw), &vod); err != nil {
		return nil, fmt.Errorf("разбор JSON FilmOn: %w", err)
	}
	var formats []model.Format
	idx := 0
	for k, s := range vod.Response.Streams {
		if s.URL == "" {
			continue
		}
		fid := s.Quality
		if fid == "" {
			fid = k
		}
		formats = append(formats, model.Format{
			ID:       fid,
			URL:      s.URL,
			Ext:      "m3u8",
			Protocol: "m3u8_native",
			HasVideo: true,
			HasAudio: true,
			Quality:  10800 - idx*100,
		})
		idx++
	}
	if len(formats) == 0 {
		return nil, fmt.Errorf("потоки FilmOn %s не найдены", id)
	}
	title := vod.Response.Title
	if title == "" {
		title = "FilmOn " + id
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: vod.Response.Description,
		Duration:    vod.Response.Duration,
		Thumbnail:   vod.Response.Poster.URL,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "filmon",
		Formats:     formats,
	}, nil
}
