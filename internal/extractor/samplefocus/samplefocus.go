// Package samplefocus — экстрактор Sample Focus samplefocus.com (1-to-1 аналог yt_dlp/extractor/samplefocus.py).
package samplefocus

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

func (e *Extractor) Name() string { return "samplefocus" }

func (e *Extractor) Domains() []string {
	return []string{"samplefocus.com", "www.samplefocus.com"}
}

var reSampleSlug = regexp.MustCompile(`/samples/([a-z0-9-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reSampleSlug.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	slug := "samplefocus"
	if m := reSampleSlug.FindStringSubmatch(u.Path); m != nil {
		slug = m[1]
	}
	apiURL := fmt.Sprintf("https://samplefocus.com/samples/%s.json", url.PathEscape(slug))
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("SampleFocus: %w", err)
	}
	return ParseSampleJSON(raw, slug, u.String())
}

type sfSample struct {
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	Description string  `json:"description"`
	Uploader    string  `json:"uploader"`
	Duration    float64 `json:"duration"`
	MP3URL      string  `json:"sample_mp3_url"`
	WAVURL      string  `json:"sample_wav_url"`
}

// ParseSampleJSON разбирает JSON-метаданные аудиосэмпла Sample Focus.
func ParseSampleJSON(raw, slug, pageURL string) (*model.VideoInfo, error) {
	var s sfSample
	if err := json.Unmarshal([]byte(raw), &s); err != nil {
		return nil, fmt.Errorf("разбор JSON SampleFocus: %w", err)
	}
	id := slug
	if s.ID != "" {
		id = s.ID
	}
	var formats []model.Format
	if s.WAVURL != "" {
		formats = append(formats, model.Format{
			ID:       "sf-wav",
			URL:      s.WAVURL,
			Ext:      "wav",
			Protocol: "https",
			HasAudio: true,
			Quality:  10999,
		})
	}
	if s.MP3URL != "" {
		formats = append(formats, model.Format{
			ID:       "sf-mp3",
			URL:      s.MP3URL,
			Ext:      "mp3",
			Protocol: "https",
			HasAudio: true,
			Quality:  10192,
		})
	}
	if len(formats) == 0 {
		return nil, fmt.Errorf("аудиопотоки SampleFocus %s не найдены", id)
	}
	title := s.Name
	if title == "" {
		title = "SampleFocus " + id
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: s.Description,
		Uploader:    s.Uploader,
		Duration:    s.Duration,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "samplefocus",
		Formats:     formats,
	}, nil
}
