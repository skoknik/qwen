// Package neteasemusic — экстрактор NetEase Cloud Music music.163.com (1-to-1 аналог yt_dlp/extractor/neteasemusic.py).
package neteasemusic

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

func (e *Extractor) Name() string { return "neteasemusic" }

func (e *Extractor) Domains() []string {
	return []string{"music.163.com", "y.music.163.com"}
}

var reNetEaseID = regexp.MustCompile(`(?:song|mv|program|playlist)\?id=(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return u.Query().Get("id") != "" || reNetEaseID.MatchString(u.Fragment)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := u.Query().Get("id")
	if id == "" {
		if m := reNetEaseID.FindStringSubmatch(u.Fragment); m != nil {
			id = m[1]
		}
	}
	if id == "" {
		return nil, fmt.Errorf("не удалось извлечь ID NetEase Music из %s", u)
	}
	apiURL := "https://music.163.com/api/song/detail/?ids=[" + url.QueryEscape(id) + "]"
	raw, err := opts.Client.GetContext(ctx, apiURL, map[string]string{"Referer": "https://music.163.com/"})
	if err != nil {
		return nil, fmt.Errorf("NetEase Music API: %w", err)
	}
	return ParseSongJSON(raw, id, u.String())
}

type neteaseResp struct {
	Songs []struct {
		ID       int64   `json:"id"`
		Name     string  `json:"name"`
		Duration float64 `json:"duration"`
		Artists  []struct {
			Name string `json:"name"`
		} `json:"artists"`
		Album struct {
			Name   string `json:"name"`
			PicURL string `json:"picUrl"`
		} `json:"album"`
		MP3URL string `json:"mp3Url"`
	} `json:"songs"`
}

// ParseSongJSON разбирает JSON трека NetEase Cloud Music.
func ParseSongJSON(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	var r neteaseResp
	if err := json.Unmarshal(data, &r); err != nil {
		return nil, fmt.Errorf("разбор JSON NetEase Music: %w", err)
	}
	if len(r.Songs) == 0 {
		return nil, fmt.Errorf("трек NetEase %s не найден", id)
	}
	s := r.Songs[0]
	audioURL := s.MP3URL
	if audioURL == "" {
		audioURL = fmt.Sprintf("https://music.163.com/song/media/outer/url?id=%s.mp3", id)
	}
	artist := ""
	if len(s.Artists) > 0 {
		artist = s.Artists[0].Name
	}
	return &model.VideoInfo{
		ID:         id,
		Title:      s.Name,
		Artist:     artist,
		Album:      s.Album.Name,
		Duration:   s.Duration / 1000.0,
		Thumbnail:  s.Album.PicURL,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "neteasemusic",
		Formats: []model.Format{{
			ID:       "netease-mp3",
			URL:      audioURL,
			Ext:      "mp3",
			Protocol: "https",
			HasVideo: false,
			HasAudio: true,
			Quality:  320,
		}},
	}, nil
}
