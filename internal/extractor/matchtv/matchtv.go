// Package matchtv — экстрактор Матч ТВ matchtv.ru (1-to-1 аналог yt_dlp/extractor/matchtv.py).
package matchtv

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

func (e *Extractor) Name() string { return "matchtv" }

func (e *Extractor) Domains() []string {
	return []string{"matchtv.ru", "news.sportbox.ru"}
}

var (
	reMatchPath   = regexp.MustCompile(`/(?:on-air|video|football|hockey|boxing|autosport)`)
	reVideoDataID = regexp.MustCompile(`data-video-id=["'](\d+)["']`)
	reHLS         = regexp.MustCompile(`https?://[^"'\s]+\.m3u8[^"'\s]*`)
)

func (e *Extractor) Accept(u *url.URL) bool {
	return reMatchPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	page, err := opts.Client.GetContext(ctx, u.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("загрузка страницы matchtv.ru: %w", err)
	}
	if m := reVideoDataID.FindSubmatch(page); m != nil {
		vid := string(m[1])
		apiURL := "https://matchtv.ru/video/data/" + vid
		if raw, err := opts.Client.GetContext(ctx, apiURL, map[string]string{"Referer": u.String()}); err == nil {
			if info, err := ParseVideoData(raw, vid, u.String()); err == nil {
				return info, nil
			}
		}
	}
	if m := reHLS.FindSubmatch(page); m != nil {
		return &model.VideoInfo{
			ID:         "matchtv",
			Title:      "Матч ТВ",
			URL:        u.String(),
			WebpageURL: u.String(),
			Extractor:  "matchtv",
			Formats: []model.Format{{
				ID:       "hls",
				URL:      string(m[0]),
				Ext:      "mp4",
				Protocol: "m3u8",
				HasVideo: true,
				HasAudio: true,
				Quality:  10720,
			}},
		}, nil
	}
	return nil, fmt.Errorf("поток matchtv.ru не найден на %s", u)
}

type matchVideoData struct {
	ID       json.RawMessage `json:"id"`
	Title    string          `json:"title"`
	Poster   string          `json:"poster"`
	Duration int             `json:"duration"`
	Stream   struct {
		HLS  string `json:"hls"`
		DASH string `json:"dash"`
	} `json:"stream"`
	URL string `json:"url"`
}

// ParseVideoData разбирает JSON с потоками matchtv.ru.
func ParseVideoData(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var d matchVideoData
	if err := json.Unmarshal(data, &d); err != nil {
		return nil, fmt.Errorf("разбор JSON matchtv.ru: %w", err)
	}
	info := &model.VideoInfo{
		ID:         fallbackID,
		Title:      d.Title,
		Thumbnail:  d.Poster,
		Duration:   float64(d.Duration),
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "matchtv",
	}
	if d.Stream.HLS != "" {
		info.Formats = append(info.Formats, model.Format{
			ID:       "hls",
			URL:      d.Stream.HLS,
			Ext:      "mp4",
			Protocol: "m3u8",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	if d.Stream.DASH != "" {
		info.Formats = append(info.Formats, model.Format{
			ID:       "dash",
			URL:      d.Stream.DASH,
			Ext:      "mp4",
			Protocol: "dash",
			HasVideo: true,
			HasAudio: true,
			Quality:  11000,
		})
	}
	if d.URL != "" && len(info.Formats) == 0 {
		info.Formats = append(info.Formats, model.Format{
			ID:       "direct",
			URL:      d.URL,
			Ext:      "mp4",
			Protocol: "m3u8",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки matchtv.ru %s не найдены", fallbackID)
	}
	return info, nil
}
