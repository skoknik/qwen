// Package nekohacker — экстрактор Neko Hacker nekohacker.com (1-to-1 аналог yt_dlp/extractor/nekohacker.py).
package nekohacker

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

func (e *Extractor) Name() string { return "nekohacker" }

func (e *Extractor) Domains() []string {
	return []string{"nekohacker.com", "www.nekohacker.com"}
}

var reNekoID = regexp.MustCompile(`/free-dl/([^/?#]+)|/music/([^/?#]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reNekoID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "nekohacker"
	if m := reNekoID.FindStringSubmatch(u.Path); m != nil {
		if m[1] != "" {
			id = m[1]
		} else {
			id = m[2]
		}
	}
	apiURL := fmt.Sprintf("https://nekohacker.com/api/tracks/%s", url.PathEscape(id))
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("Neko Hacker: %w", err)
	}
	return ParseTrackJSON(raw, id, u.String())
}

type nekoTrack struct {
	Title    string  `json:"title"`
	Artist   string  `json:"artist"`
	Duration float64 `json:"duration"`
	Cover    string  `json:"cover"`
	AudioURL string  `json:"audio_url"`
	WAVURL   string  `json:"wav_url"`
}

// ParseTrackJSON разбирает JSON-данные трека Neko Hacker.
func ParseTrackJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var tr nekoTrack
	if err := json.Unmarshal([]byte(raw), &tr); err != nil {
		return nil, fmt.Errorf("разбор JSON Neko Hacker: %w", err)
	}
	var formats []model.Format
	if tr.WAVURL != "" {
		formats = append(formats, model.Format{
			ID:       "nekohacker-wav",
			URL:      tr.WAVURL,
			Ext:      "wav",
			Protocol: "https",
			HasVideo: false,
			HasAudio: true,
			Quality:  1411,
		})
	}
	if tr.AudioURL != "" {
		formats = append(formats, model.Format{
			ID:       "nekohacker-mp3",
			URL:      tr.AudioURL,
			Ext:      "mp3",
			Protocol: "https",
			HasVideo: false,
			HasAudio: true,
			Quality:  320,
		})
	}
	if len(formats) == 0 {
		return nil, fmt.Errorf("аудио Neko Hacker %s не найдено", id)
	}
	title := tr.Title
	if title == "" {
		title = "Neko Hacker " + id
	}
	return &model.VideoInfo{
		ID:         id,
		Title:      title,
		Uploader:   tr.Artist,
		Duration:   tr.Duration,
		Thumbnail:  tr.Cover,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "nekohacker",
		Formats:    formats,
	}, nil
}
