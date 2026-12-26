// Package bandcamp — экстрактор Bandcamp (1-to-1 аналог yt_dlp/extractor/bandcamp.py).
package bandcamp

import (
	"context"
	"encoding/json"
	"fmt"
	"html"
	"net/url"
	"regexp"
	"strconv"
	"strings"

	"github.com/godl/godl/internal/extractor"
	"github.com/godl/godl/internal/model"
)

func init() { extractor.Register(&Extractor{}) }

type Extractor struct{}

func (e *Extractor) Name() string { return "bandcamp" }

func (e *Extractor) Domains() []string {
	return []string{"bandcamp.com"}
}

var reTralbum = regexp.MustCompile(`data-tralbum="([^"]+)"`)

func (e *Extractor) Accept(u *url.URL) bool {
	return strings.HasPrefix(u.Path, "/track/") || strings.HasPrefix(u.Path, "/album/")
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	raw, err := opts.Client.GetContext(ctx, u.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("загрузка страницы Bandcamp: %w", err)
	}
	return ParseHTML(string(raw), u.String())
}

type tralbumData struct {
	ID      int64  `json:"id"`
	Artist  string `json:"artist"`
	Current struct {
		Title string `json:"title"`
	} `json:"current"`
	TrackInfo []struct {
		ID       int64             `json:"id"`
		TrackNum int               `json:"track_num"`
		Title    string            `json:"title"`
		Duration float64           `json:"duration"`
		File     map[string]string `json:"file"`
	} `json:"trackinfo"`
}

// ParseHTML извлекает треки и MP3-потоки из data-tralbum HTML-страницы Bandcamp.
func ParseHTML(body, pageURL string) (*model.VideoInfo, error) {
	m := reTralbum.FindStringSubmatch(body)
	if m == nil {
		return nil, fmt.Errorf("атрибут data-tralbum не найден на странице Bandcamp")
	}
	var tr tralbumData
	if err := json.Unmarshal([]byte(html.UnescapeString(m[1])), &tr); err != nil {
		return nil, fmt.Errorf("разбор data-tralbum Bandcamp: %w", err)
	}
	if len(tr.TrackInfo) == 0 {
		return nil, fmt.Errorf("треки Bandcamp не найдены")
	}

	buildTrack := func(idx int) *model.VideoInfo {
		tk := tr.TrackInfo[idx]
		vi := &model.VideoInfo{
			ID:            strconv.FormatInt(tk.ID, 10),
			Title:         tk.Title,
			Uploader:      tr.Artist,
			Duration:      tk.Duration,
			URL:           pageURL,
			WebpageURL:    pageURL,
			Extractor:     "bandcamp",
			PlaylistIndex: idx + 1,
		}
		for k, streamURL := range tk.File {
			if streamURL == "" {
				continue
			}
			vi.Formats = append(vi.Formats, model.Format{
				ID:       k,
				URL:      streamURL,
				Ext:      "mp3",
				VCodec:   "none",
				ACodec:   "mp3",
				Protocol: "https",
				TBR:      128,
				HasVideo: false,
				HasAudio: true,
				Quality:  128,
				Label:    k,
			})
		}
		return vi
	}

	if len(tr.TrackInfo) == 1 {
		vi := buildTrack(0)
		if len(vi.Formats) == 0 {
			return nil, fmt.Errorf("аудиопоток трека Bandcamp недоступен")
		}
		return vi, nil
	}

	entries := make([]*model.VideoInfo, 0, len(tr.TrackInfo))
	for i := range tr.TrackInfo {
		if tk := buildTrack(i); len(tk.Formats) > 0 {
			entries = append(entries, tk)
		}
	}
	if len(entries) == 0 {
		return nil, fmt.Errorf("нет доступных треков в альбоме Bandcamp")
	}
	return &model.VideoInfo{
		ID:            strconv.FormatInt(tr.ID, 10),
		Title:         tr.Current.Title,
		Uploader:      tr.Artist,
		Playlist:      tr.Current.Title,
		PlaylistID:    strconv.FormatInt(tr.ID, 10),
		PlaylistCount: len(entries),
		URL:           pageURL,
		WebpageURL:    pageURL,
		Extractor:     "bandcamp:album",
		Entries:       entries,
	}, nil
}
