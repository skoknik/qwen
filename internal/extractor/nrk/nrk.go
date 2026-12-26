// Package nrk — экстрактор NRK TV / NRK Radio tv.nrk.no (1-to-1 аналог yt_dlp/extractor/nrk.py).
package nrk

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"regexp"
	"strings"

	"github.com/godl/godl/internal/extractor"
	"github.com/godl/godl/internal/model"
)

func init() { extractor.Register(&Extractor{}) }

type Extractor struct{}

func (e *Extractor) Name() string { return "nrk" }

func (e *Extractor) Domains() []string {
	return []string{"tv.nrk.no", "radio.nrk.no", "nrk.no", "nrksuper.no"}
}

var reNRKID = regexp.MustCompile(`(?i)\b([a-z]{4}\d{8})\b`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reNRKID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reNRKID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь NRK ID из %s", u)
	}
	id := strings.ToUpper(m[1])
	apiURL := "https://psapi.nrk.no/playback/manifest/program/" + id
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("NRK PSAPI: %w", err)
	}
	return ParseManifest(raw, id, u.String())
}

type nrkManifest struct {
	ID       string `json:"id"`
	Playable struct {
		Assets []struct {
			URL      string `json:"url"`
			Format   string `json:"format"`
			MimeType string `json:"mimeType"`
		} `json:"assets"`
		Duration string `json:"duration"`
	} `json:"playable"`
	Preplay struct {
		Titles struct {
			Title    string `json:"title"`
			Subtitle string `json:"subtitle"`
		} `json:"titles"`
		Description string `json:"description"`
		Poster      struct {
			Images []struct {
				URL string `json:"url"`
			} `json:"images"`
		} `json:"poster"`
	} `json:"preplay"`
}

// ParseManifest разбирает JSON-манифест psapi.nrk.no/playback/manifest.
func ParseManifest(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	var m nrkManifest
	if err := json.Unmarshal(data, &m); err != nil {
		return nil, fmt.Errorf("разбор JSON NRK: %w", err)
	}
	thumb := ""
	if len(m.Preplay.Poster.Images) > 0 {
		thumb = m.Preplay.Poster.Images[0].URL
	}
	title := m.Preplay.Titles.Title
	if m.Preplay.Titles.Subtitle != "" && title != "" {
		title = title + " - " + m.Preplay.Titles.Subtitle
	}
	info := &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: m.Preplay.Description,
		Thumbnail:   thumb,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "nrk",
	}
	for i, a := range m.Playable.Assets {
		if a.URL == "" {
			continue
		}
		proto := "https"
		ext := "mp4"
		if strings.EqualFold(a.Format, "HLS") || strings.Contains(a.URL, ".m3u8") {
			proto = "m3u8"
		} else if strings.EqualFold(a.Format, "MP3") || strings.Contains(a.MimeType, "audio") {
			ext = "mp3"
		}
		info.Formats = append(info.Formats, model.Format{
			ID:       fmt.Sprintf("nrk-%d", i),
			URL:      a.URL,
			Ext:      ext,
			Protocol: proto,
			HasVideo: ext != "mp3",
			HasAudio: true,
			Quality:  10720,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки NRK %s не найдены", id)
	}
	return info, nil
}
