// Package dlf — экстрактор Deutschlandfunk deutschlandfunk.de (1-to-1 аналог yt_dlp/extractor/dlf.py).
package dlf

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

func (e *Extractor) Name() string { return "dlf" }

func (e *Extractor) Domains() []string {
	return []string{"deutschlandfunk.de", "www.deutschlandfunk.de", "deutschlandfunkkultur.de", "deutschlandfunknova.de"}
}

var reDLFID = regexp.MustCompile(`-([0-9]+)\.html`)
var reDLFAudio = regexp.MustCompile(`data-audio=["'](\{[^"']+\})["']`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reDLFID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reDLFID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID Deutschlandfunk из %s", u)
	}
	id := m[1]
	page, err := opts.Client.GetContext(ctx, u.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("загрузка Deutschlandfunk: %w", err)
	}
	am := reDLFAudio.FindSubmatch(page)
	if am == nil {
		return nil, fmt.Errorf("аудиоданные Deutschlandfunk %s не найдены", id)
	}
	return ParseAudioJSON(am[1], id, u.String())
}

type dlfResp struct {
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	AudioURL    string  `json:"audioUrl"`
}

// ParseAudioJSON разбирает JSON аудиовыпуска Deutschlandfunk.
func ParseAudioJSON(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	var resp dlfResp
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("разбор JSON Deutschlandfunk: %w", err)
	}
	if resp.AudioURL == "" {
		return nil, fmt.Errorf("аудиопоток Deutschlandfunk %s не найден", id)
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       resp.Title,
		Description: resp.Description,
		Duration:    resp.Duration,
		Uploader:    "Deutschlandfunk",
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "dlf",
		Formats: []model.Format{{
			ID:       "mp3",
			URL:      resp.AudioURL,
			Ext:      "mp3",
			ACodec:   "mp3",
			VCodec:   "none",
			Protocol: "https",
			HasVideo: false,
			HasAudio: true,
			Quality:  1000,
		}},
	}, nil
}
