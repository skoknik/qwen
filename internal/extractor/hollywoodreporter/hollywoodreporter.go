// Package hollywoodreporter — экстрактор The Hollywood Reporter hollywoodreporter.com (1-to-1 аналог yt_dlp/extractor/hollywoodreporter.py).
package hollywoodreporter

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

func (e *Extractor) Name() string { return "hollywoodreporter" }

func (e *Extractor) Domains() []string {
	return []string{"hollywoodreporter.com", "www.hollywoodreporter.com"}
}

var (
	reTHRPath  = regexp.MustCompile(`/(?:video|movies|tv)/[^/]+`)
	reTHREmbed = regexp.MustCompile(`data-media-id="([a-zA-Z0-9_-]+)"`)
)

func (e *Extractor) Accept(u *url.URL) bool {
	return reTHRPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	rawHTML, err := opts.Client.GetContext(ctx, u.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("Hollywood Reporter HTML: %w", err)
	}
	m := reTHREmbed.FindSubmatch(rawHTML)
	if m == nil {
		return nil, fmt.Errorf("media ID The Hollywood Reporter не найден на %s", u)
	}
	apiURL := "https://cdn.jwplayer.com/v2/media/" + string(m[1])
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("Hollywood Reporter Media API: %w", err)
	}
	return ParsePlaylistJSON(raw, string(m[1]), u.String())
}

type thrPlaylist struct {
	Playlist []struct {
		MediaID     string  `json:"mediaid"`
		Title       string  `json:"title"`
		Description string  `json:"description"`
		Duration    float64 `json:"duration"`
		Image       string  `json:"image"`
		Sources     []struct {
			File   string `json:"file"`
			Type   string `json:"type"`
			Width  int    `json:"width"`
			Height int    `json:"height"`
		} `json:"sources"`
	} `json:"playlist"`
}

// ParsePlaylistJSON разбирает JSON плейлиста The Hollywood Reporter.
func ParsePlaylistJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var pl thrPlaylist
	if err := json.Unmarshal(data, &pl); err != nil {
		return nil, fmt.Errorf("разбор JSON Hollywood Reporter: %w", err)
	}
	if len(pl.Playlist) == 0 {
		return nil, fmt.Errorf("плейлист Hollywood Reporter пуст")
	}
	item := pl.Playlist[0]
	id := item.MediaID
	if id == "" {
		id = fallbackID
	}
	info := &model.VideoInfo{
		ID:          id,
		Title:       item.Title,
		Description: item.Description,
		Duration:    item.Duration,
		Thumbnail:   item.Image,
		Uploader:    "The Hollywood Reporter",
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "hollywoodreporter",
	}
	for i, s := range item.Sources {
		if s.File == "" {
			continue
		}
		proto := "https"
		manifest := ""
		if s.Type == "application/vnd.apple.mpegurl" {
			proto = "m3u8"
			manifest = s.File
		}
		q := s.Height * 10
		if q == 0 {
			q = 10800
		}
		info.Formats = append(info.Formats, model.Format{
			ID: fmt.Sprintf("src-%d", i), URL: s.File, ManifestURL: manifest,
			Ext: "mp4", Protocol: proto, Width: s.Width, Height: s.Height,
			HasVideo: true, HasAudio: true, Quality: q,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки Hollywood Reporter %s не найдены", id)
	}
	return info, nil
}
