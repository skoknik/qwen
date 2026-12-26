// Package palcomp3 — экстрактор Palco MP3 palcomp3.com.br (1-to-1 аналог yt_dlp/extractor/palcomp3.py).
package palcomp3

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

func (e *Extractor) Name() string { return "palcomp3" }

func (e *Extractor) Domains() []string {
	return []string{"palcomp3.com.br", "www.palcomp3.com.br", "palcomp3.com"}
}

var rePalcoPath = regexp.MustCompile(`^/([a-z0-9-]+)/([a-z0-9-]+)/?$`)

func (e *Extractor) Accept(u *url.URL) bool {
	return rePalcoPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	artist, song := "palcomp3", "track"
	if m := rePalcoPath.FindStringSubmatch(u.Path); m != nil {
		artist, song = m[1], m[2]
	}
	apiURL := fmt.Sprintf("https://www.palcomp3.com.br/api/song/%s/%s", url.PathEscape(artist), url.PathEscape(song))
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("PalcoMP3: %w", err)
	}
	return ParseTrackJSON(raw, artist+"-"+song, u.String())
}

type palcoTrack struct {
	ID        string  `json:"id"`
	Title     string  `json:"title"`
	Artist    string  `json:"artist"`
	Duration  float64 `json:"duration"`
	Thumbnail string  `json:"thumbnail"`
	MP3URL    string  `json:"mp3_url"`
}

// ParseTrackJSON разбирает JSON-метаданные трека Palco MP3.
func ParseTrackJSON(raw, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var t palcoTrack
	if err := json.Unmarshal([]byte(raw), &t); err != nil {
		return nil, fmt.Errorf("разбор JSON PalcoMP3: %w", err)
	}
	id := fallbackID
	if t.ID != "" {
		id = t.ID
	}
	if t.MP3URL == "" {
		return nil, fmt.Errorf("аудиопоток PalcoMP3 %s не найден", id)
	}
	title := t.Title
	if title == "" {
		title = "Palco MP3 " + id
	}
	return &model.VideoInfo{
		ID:         id,
		Title:      title,
		Uploader:   t.Artist,
		Duration:   t.Duration,
		Thumbnail:  t.Thumbnail,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "palcomp3",
		Formats: []model.Format{{
			ID:       "palco-mp3",
			URL:      t.MP3URL,
			Ext:      "mp3",
			Protocol: "https",
			HasAudio: true,
			Quality:  10192,
		}},
	}, nil
}
