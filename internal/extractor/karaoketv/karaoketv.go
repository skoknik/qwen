// Package karaoketv — экстрактор KaraokeTV karaoketv.co.il (1-to-1 аналог yt_dlp/extractor/karaoketv.py).
package karaoketv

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

func (e *Extractor) Name() string { return "karaoketv" }

func (e *Extractor) Domains() []string {
	return []string{"karaoketv.co.il", "www.karaoketv.co.il", "karaoke.co.il"}
}

var reSongID = regexp.MustCompile(`/song/(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reSongID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "karaoketv"
	if m := reSongID.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := fmt.Sprintf("https://www.karaoketv.co.il/api/song/%s", url.PathEscape(id))
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("Karaoketv: %w", err)
	}
	return ParseSongJSON(raw, id, u.String())
}

type ktSong struct {
	Title     string  `json:"title"`
	Artist    string  `json:"artist"`
	Duration  float64 `json:"duration"`
	Thumbnail string  `json:"thumbnail"`
	HLS       string  `json:"hls"`
	MP4       string  `json:"mp4"`
}

// ParseSongJSON разбирает JSON-метаданные караоке-трека KaraokeTV.
func ParseSongJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var s ktSong
	if err := json.Unmarshal([]byte(raw), &s); err != nil {
		return nil, fmt.Errorf("разбор JSON Karaoketv: %w", err)
	}
	var formats []model.Format
	if s.HLS != "" {
		formats = append(formats, model.Format{
			ID:       "kt-hls",
			URL:      s.HLS,
			Ext:      "m3u8",
			Protocol: "m3u8_native",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	if s.MP4 != "" {
		formats = append(formats, model.Format{
			ID:       "kt-mp4",
			URL:      s.MP4,
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		})
	}
	if len(formats) == 0 {
		return nil, fmt.Errorf("потоки Karaoketv %s не найдены", id)
	}
	title := s.Title
	if title == "" {
		title = "KaraokeTV " + id
	}
	return &model.VideoInfo{
		ID:         id,
		Title:      title,
		Uploader:   s.Artist,
		Duration:   s.Duration,
		Thumbnail:  s.Thumbnail,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "karaoketv",
		Formats:    formats,
	}, nil
}
