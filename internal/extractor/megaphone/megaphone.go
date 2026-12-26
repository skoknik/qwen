// Package megaphone — экстрактор Megaphone.fm podcast player (1-to-1 аналог yt_dlp/extractor/megaphone.py).
package megaphone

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

func (e *Extractor) Name() string { return "megaphone" }

func (e *Extractor) Domains() []string {
	return []string{"player.megaphone.fm", "playlist.megaphone.fm", "megaphone.fm"}
}

var reMegaphoneID = regexp.MustCompile(`/([A-Z]{2,5}\d{6,})`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reMegaphoneID.MatchString(u.Path) || u.Query().Get("e") != ""
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := u.Query().Get("e")
	if id == "" {
		if m := reMegaphoneID.FindStringSubmatch(u.Path); m != nil {
			id = m[1]
		}
	}
	if id == "" {
		return nil, fmt.Errorf("не удалось извлечь ID Megaphone из %s", u)
	}
	htmlDoc, err := extractor.DownloadWebpage(ctx, u.String(), opts, nil)
	if err != nil {
		return nil, fmt.Errorf("Megaphone player: %w", err)
	}
	return ParsePlayerHTML(htmlDoc, id, u.String())
}

var reMegaphoneEpisode = regexp.MustCompile(`var\s+episode\s*=\s*(\{.*?\});`)

type megaphoneEpisode struct {
	UID        string  `json:"uid"`
	Title      string  `json:"title"`
	Summary    string  `json:"summary"`
	Author     string  `json:"author"`
	Duration   float64 `json:"duration"`
	ImageURL   string  `json:"imageUrl"`
	EpisodeURL string  `json:"episodeUrl"`
}

// ParsePlayerHTML извлекает объект episode из HTML плеера Megaphone.fm.
func ParsePlayerHTML(htmlDoc, id, pageURL string) (*model.VideoInfo, error) {
	m := reMegaphoneEpisode.FindStringSubmatch(htmlDoc)
	if m == nil {
		return nil, fmt.Errorf("объект episode Megaphone %s не найден", id)
	}
	var ep megaphoneEpisode
	if err := json.Unmarshal([]byte(m[1]), &ep); err != nil {
		return nil, fmt.Errorf("разбор JSON Megaphone: %w", err)
	}
	audioURL := ep.EpisodeURL
	if audioURL != "" && audioURL[0] == '/' {
		audioURL = "https:" + audioURL
	}
	if audioURL == "" {
		return nil, fmt.Errorf("аудио URL Megaphone %s не найден", id)
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       ep.Title,
		Description: ep.Summary,
		Uploader:    ep.Author,
		Duration:    ep.Duration,
		Thumbnail:   ep.ImageURL,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "megaphone",
		Formats: []model.Format{{
			ID:       "megaphone-mp3",
			URL:      audioURL,
			Ext:      "mp3",
			Protocol: "https",
			HasVideo: false,
			HasAudio: true,
			Quality:  128,
		}},
	}, nil
}
