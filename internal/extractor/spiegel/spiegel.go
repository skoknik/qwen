// Package spiegel — экстрактор Der Spiegel spiegel.de (1-to-1 аналог yt_dlp/extractor/spiegel.py).
package spiegel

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

func (e *Extractor) Name() string { return "spiegel" }

func (e *Extractor) Domains() []string {
	return []string{"spiegel.de", "www.spiegel.de"}
}

var reSpiegelUUID = regexp.MustCompile(`-a-([0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12})`)
var reSpiegelJW = regexp.MustCompile(`data-media-id=["']([A-Za-z0-9]{8})["']`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reSpiegelUUID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	page, err := opts.Client.GetContext(ctx, u.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("загрузка Spiegel: %w", err)
	}
	m := reSpiegelJW.FindSubmatch(page)
	if m == nil {
		return nil, fmt.Errorf("JWPlayer ID Spiegel не найден на %s", u)
	}
	jwID := string(m[1])
	apiURL := "https://cdn.jwplayer.com/v2/media/" + jwID
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("Spiegel JWPlayer API: %w", err)
	}
	return ParseJWJSON(raw, jwID, u.String())
}

type spiegelJW struct {
	Title    string `json:"title"`
	Playlist []struct {
		MediaID  string  `json:"mediaid"`
		Title    string  `json:"title"`
		Duration float64 `json:"duration"`
		Image    string  `json:"image"`
		Sources  []struct {
			File   string `json:"file"`
			Type   string `json:"type"`
			Width  int    `json:"width"`
			Height int    `json:"height"`
		} `json:"sources"`
	} `json:"playlist"`
}

// ParseJWJSON разбирает JWPlayer v2 JSON для Der Spiegel.
func ParseJWJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var resp spiegelJW
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("разбор JSON Spiegel: %w", err)
	}
	if len(resp.Playlist) == 0 {
		return nil, fmt.Errorf("плейлист Spiegel %s пуст", fallbackID)
	}
	it := resp.Playlist[0]
	id := it.MediaID
	if id == "" {
		id = fallbackID
	}
	title := it.Title
	if title == "" {
		title = resp.Title
	}
	info := &model.VideoInfo{
		ID:         id,
		Title:      title,
		Duration:   it.Duration,
		Thumbnail:  it.Image,
		Uploader:   "DER SPIEGEL",
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "spiegel",
	}
	for i, s := range it.Sources {
		if s.File == "" {
			continue
		}
		proto := "https"
		if s.Type == "application/vnd.apple.mpegurl" {
			proto = "m3u8"
		}
		info.Formats = append(info.Formats, model.Format{
			ID:       fmt.Sprintf("sp-%d", i),
			URL:      s.File,
			Ext:      "mp4",
			Protocol: proto,
			Width:    s.Width,
			Height:   s.Height,
			HasVideo: true,
			HasAudio: true,
			Quality:  10000 + s.Height,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки Spiegel %s не найдены", id)
	}
	return info, nil
}
