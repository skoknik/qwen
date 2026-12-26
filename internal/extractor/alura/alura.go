// Package alura — экстрактор Alura (Бразилия) cursos.alura.com.br (1-to-1 аналог yt_dlp/extractor/alura.py).
package alura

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

func (e *Extractor) Name() string { return "alura" }

func (e *Extractor) Domains() []string {
	return []string{"cursos.alura.com.br", "alura.com.br", "www.alura.com.br"}
}

var reAluraTask = regexp.MustCompile(`/course/([^/]+)/task/(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reAluraTask.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reAluraTask.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID урока Alura из %s", u)
	}
	apiURL := "https://cursos.alura.com.br/course/" + m[1] + "/task/" + m[2] + "/video"
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("Alura API: %w", err)
	}
	return ParseVideoSourcesJSON(raw, m[2], u.String())
}

type aluraSource struct {
	Quality string `json:"quality"`
	Link    string `json:"link"`
	MP4     string `json:"mp4"`
}

// ParseVideoSourcesJSON разбирает JSON источников видеоурока Alura.
func ParseVideoSourcesJSON(data []byte, taskID, pageURL string) (*model.VideoInfo, error) {
	var sources []aluraSource
	if err := json.Unmarshal(data, &sources); err != nil {
		return nil, fmt.Errorf("разбор JSON Alura: %w", err)
	}
	info := &model.VideoInfo{
		ID:         taskID,
		Title:      "Alura Lesson " + taskID,
		Uploader:   "Alura",
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "alura",
	}
	for i, s := range sources {
		u := s.Link
		if u == "" {
			u = s.MP4
		}
		if u == "" {
			continue
		}
		fid := s.Quality
		if fid == "" {
			fid = fmt.Sprintf("q-%d", i)
		}
		q := 10720
		if s.Quality == "hd" {
			q = 10800
		}
		info.Formats = append(info.Formats, model.Format{
			ID: fid, URL: u,
			Ext: "mp4", Protocol: "https", HasVideo: true, HasAudio: true, Quality: q,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки Alura %s не найдены", taskID)
	}
	return info, nil
}
