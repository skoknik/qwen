// Package c56 — экстрактор 56.com (Китай) 56.com (1-to-1 аналог yt_dlp/extractor/c56.py).
package c56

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

func (e *Extractor) Name() string { return "c56" }

func (e *Extractor) Domains() []string {
	return []string{"56.com", "www.56.com"}
}

var reC56Path = regexp.MustCompile(`/u\d+/v_([a-zA-Z0-9]+)\.html`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reC56Path.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "c56"
	if m := reC56Path.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := fmt.Sprintf("https://vxml.56.com/json/%s/", id)
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("56.com: %w", err)
	}
	return ParseVideoJSON(raw, id, u.String())
}

type c56Resp struct {
	Info struct {
		Subject  string  `json:"Subject"`
		Duration float64 `json:"duration"`
		BImg     string  `json:"bimg"`
		RFiles   []struct {
			URL  string `json:"url"`
			Type string `json:"type"`
		} `json:"rfiles"`
	} `json:"info"`
}

// ParseVideoJSON разбирает JSON-метаданные видео 56.com.
func ParseVideoJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var r c56Resp
	if err := json.Unmarshal([]byte(raw), &r); err != nil {
		return nil, fmt.Errorf("разбор JSON 56.com: %w", err)
	}
	var formats []model.Format
	for i, f := range r.Info.RFiles {
		if f.URL == "" {
			continue
		}
		fid := f.Type
		if fid == "" {
			fid = fmt.Sprintf("c56-%d", i)
		}
		formats = append(formats, model.Format{
			ID:       fid,
			URL:      f.URL,
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720 - i*100,
		})
	}
	if len(formats) == 0 {
		return nil, fmt.Errorf("видеофайлы 56.com %s не найдены", id)
	}
	title := r.Info.Subject
	if title == "" {
		title = "56.com " + id
	}
	return &model.VideoInfo{
		ID:         id,
		Title:      title,
		Duration:   r.Info.Duration,
		Thumbnail:  r.Info.BImg,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "c56",
		Formats:    formats,
	}, nil
}
