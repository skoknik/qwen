// Package jiosaavn — экстрактор музыки JioSaavn jiosaavn.com (1-to-1 аналог yt_dlp/extractor/jiosaavn.py).
package jiosaavn

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"regexp"
	"strconv"

	"github.com/godl/godl/internal/extractor"
	"github.com/godl/godl/internal/model"
)

func init() { extractor.Register(&Extractor{}) }

type Extractor struct{}

func (e *Extractor) Name() string { return "jiosaavn" }

func (e *Extractor) Domains() []string {
	return []string{"jiosaavn.com", "www.jiosaavn.com", "saavn.com", "www.saavn.com"}
}

var reJioSaavnID = regexp.MustCompile(`/(?:song|album|featured)/[^/]+/([A-Za-z0-9_-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reJioSaavnID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reJioSaavnID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь токен JioSaavn из %s", u)
	}
	apiURL := "https://www.jiosaavn.com/api.php?__call=webapi.get&token=" + url.QueryEscape(m[1]) + "&type=song&format=json"
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("JioSaavn API: %w", err)
	}
	return ParseSongJSON(raw, m[1], u.String())
}

type jioSong struct {
	Songs []struct {
		ID       string `json:"id"`
		Title    string `json:"song"`
		Artist   string `json:"primary_artists"`
		Duration string `json:"duration"`
		Image    string `json:"image"`
		MediaURL string `json:"media_preview_url"`
	} `json:"songs"`
}

// ParseSongJSON разбирает JSON jiosaavn.com/api.php.
func ParseSongJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var r jioSong
	if err := json.Unmarshal(data, &r); err != nil {
		return nil, fmt.Errorf("разбор JSON JioSaavn: %w", err)
	}
	if len(r.Songs) == 0 || r.Songs[0].MediaURL == "" {
		return nil, fmt.Errorf("трек JioSaavn %s не найден", fallbackID)
	}
	s := r.Songs[0]
	id := s.ID
	if id == "" {
		id = fallbackID
	}
	dur, _ := strconv.ParseFloat(s.Duration, 64)
	return &model.VideoInfo{
		ID:         id,
		Title:      s.Title,
		Uploader:   s.Artist,
		Duration:   dur,
		Thumbnail:  s.Image,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "jiosaavn",
		Formats: []model.Format{{
			ID: "aac-320", URL: s.MediaURL,
			Ext: "m4a", ACodec: "aac", Protocol: "https", HasVideo: false, HasAudio: true, Quality: 320,
		}},
	}, nil
}
