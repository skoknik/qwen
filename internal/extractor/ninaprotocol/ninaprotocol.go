// Package ninaprotocol — экстрактор Nina Protocol ninaprotocol.com (1-to-1 аналог yt_dlp/extractor/ninaprotocol.py).
package ninaprotocol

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

func (e *Extractor) Name() string { return "ninaprotocol" }

func (e *Extractor) Domains() []string {
	return []string{"ninaprotocol.com", "www.ninaprotocol.com"}
}

var reNinaID = regexp.MustCompile(`/releases/([a-zA-Z0-9_-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reNinaID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "ninaprotocol"
	if m := reNinaID.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := fmt.Sprintf("https://api.ninaprotocol.com/v1/releases/%s", url.PathEscape(id))
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("NinaProtocol: %w", err)
	}
	return ParseReleaseJSON(raw, id, u.String())
}

type ninaRelease struct {
	Release struct {
		Metadata struct {
			Name        string `json:"name"`
			Description string `json:"description"`
			Image       string `json:"image"`
			Properties  struct {
				Artist string `json:"artist"`
				Files  []struct {
					URI      string  `json:"uri"`
					Type     string  `json:"type"`
					Duration float64 `json:"duration"`
				} `json:"files"`
			} `json:"properties"`
		} `json:"metadata"`
	} `json:"release"`
}

// ParseReleaseJSON разбирает JSON-релиз Nina Protocol.
func ParseReleaseJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var r ninaRelease
	if err := json.Unmarshal([]byte(raw), &r); err != nil {
		return nil, fmt.Errorf("разбор JSON NinaProtocol: %w", err)
	}
	meta := r.Release.Metadata
	var formats []model.Format
	var dur float64
	for i, f := range meta.Properties.Files {
		if f.URI == "" {
			continue
		}
		if dur == 0 && f.Duration > 0 {
			dur = f.Duration
		}
		ext := "mp3"
		if f.Type == "audio/flac" {
			ext = "flac"
		} else if f.Type == "audio/wav" {
			ext = "wav"
		}
		formats = append(formats, model.Format{
			ID:       fmt.Sprintf("nina-%d", i),
			URL:      f.URI,
			Ext:      ext,
			Protocol: "https",
			HasVideo: false,
			HasAudio: true,
			Quality:  320,
		})
	}
	if len(formats) == 0 {
		return nil, fmt.Errorf("аудиофайлы NinaProtocol %s не найдены", id)
	}
	title := meta.Name
	if title == "" {
		title = "Nina Protocol " + id
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: meta.Description,
		Uploader:    meta.Properties.Artist,
		Duration:    dur,
		Thumbnail:   meta.Image,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "ninaprotocol",
		Formats:     formats,
	}, nil
}
