// Package musescore — экстрактор партитур и аудио MuseScore musescore.com (1-to-1 аналог yt_dlp/extractor/musescore.py).
package musescore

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

func (e *Extractor) Name() string { return "musescore" }

func (e *Extractor) Domains() []string {
	return []string{"musescore.com", "www.musescore.com"}
}

var reMSID = regexp.MustCompile(`/scores/(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reMSID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reMSID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID MuseScore из %s", u)
	}
	apiURL := "https://musescore.com/api/jmuse?id=" + m[1] + "&type=mp3"
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("MuseScore API: %w", err)
	}
	return ParseScoreJSON(raw, m[1], u.String())
}

type msScore struct {
	Info struct {
		Title    string  `json:"title"`
		Author   string  `json:"author"`
		Duration float64 `json:"duration"`
		URL      string  `json:"url"`
	} `json:"info"`
}

// ParseScoreJSON разбирает JSON jmuse для аудиодорожки MuseScore.
func ParseScoreJSON(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	var s msScore
	if err := json.Unmarshal(data, &s); err != nil {
		return nil, fmt.Errorf("разбор JSON MuseScore: %w", err)
	}
	if s.Info.URL == "" {
		return nil, fmt.Errorf("аудиофайл MuseScore %s не найден", id)
	}
	return &model.VideoInfo{
		ID:         id,
		Title:      s.Info.Title,
		Uploader:   s.Info.Author,
		Duration:   s.Info.Duration,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "musescore",
		Formats: []model.Format{{
			ID: "mp3", URL: s.Info.URL,
			Ext: "mp3", Protocol: "https", HasVideo: false, HasAudio: true, Quality: 192,
		}},
	}, nil
}
