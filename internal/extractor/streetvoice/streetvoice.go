// Package streetvoice — экстрактор StreetVoice (Тайвань) streetvoice.com (1-to-1 аналог yt_dlp/extractor/streetvoice.py).
package streetvoice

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

func (e *Extractor) Name() string { return "streetvoice" }

func (e *Extractor) Domains() []string {
	return []string{"streetvoice.com", "www.streetvoice.com"}
}

var reSVSongID = regexp.MustCompile(`/songs/(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reSVSongID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reSVSongID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID трека StreetVoice из %s", u)
	}
	apiURL := "https://streetvoice.com/api/v5/song/" + m[1] + "/"
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("StreetVoice API: %w", err)
	}
	return ParseSongJSON(raw, m[1], u.String())
}

type svSong struct {
	ID       int     `json:"id"`
	Name     string  `json:"name"`
	Length   float64 `json:"length"`
	Image    string  `json:"image"`
	File     string  `json:"file"`
	HLS      string  `json:"hls"`
	User     struct {
		Nickname string `json:"nickname"`
	} `json:"user"`
}

// ParseSongJSON разбирает JSON трека StreetVoice API v5.
func ParseSongJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var s svSong
	if err := json.Unmarshal(data, &s); err != nil {
		return nil, fmt.Errorf("разбор JSON StreetVoice: %w", err)
	}
	id := fallbackID
	if s.ID > 0 {
		id = fmt.Sprintf("%d", s.ID)
	}
	uploader := s.User.Nickname
	if uploader == "" {
		uploader = "StreetVoice"
	}
	info := &model.VideoInfo{
		ID:         id,
		Title:      s.Name,
		Duration:   s.Length,
		Thumbnail:  s.Image,
		Uploader:   uploader,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "streetvoice",
	}
	if s.HLS != "" {
		info.Formats = append(info.Formats, model.Format{
			ID: "hls", URL: s.HLS, ManifestURL: s.HLS,
			Ext: "m4a", Protocol: "m3u8", HasVideo: false, HasAudio: true, Quality: 320,
		})
	}
	if s.File != "" {
		info.Formats = append(info.Formats, model.Format{
			ID: "mp3", URL: s.File,
			Ext: "mp3", Protocol: "https", HasVideo: false, HasAudio: true, Quality: 256,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("аудио StreetVoice %s не найдено", id)
	}
	return info, nil
}
