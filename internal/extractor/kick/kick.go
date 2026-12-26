// Package kick — экстрактор Kick.com (1-to-1 аналог yt_dlp/extractor/kick.py).
package kick

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"regexp"
	"strings"

	"github.com/godl/godl/internal/extractor"
	"github.com/godl/godl/internal/model"
)

func init() { extractor.Register(&Extractor{}) }

type Extractor struct{}

func (e *Extractor) Name() string { return "kick" }

func (e *Extractor) Domains() []string {
	return []string{"kick.com"}
}

var (
	reVOD     = regexp.MustCompile(`^/video/([0-9a-fA-F-]+)`)
	reChannel = regexp.MustCompile(`^/([A-Za-z0-9_-]+)/?$`)
)

func (e *Extractor) Accept(u *url.URL) bool {
	return reVOD.MatchString(u.Path) || reChannel.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	hdrs := map[string]string{
		"Accept":  "application/json",
		"Referer": "https://kick.com/",
	}
	if m := reVOD.FindStringSubmatch(u.Path); m != nil {
		raw, err := opts.Client.GetContext(ctx, "https://kick.com/api/v1/video/"+m[1], hdrs)
		if err != nil {
			return nil, fmt.Errorf("загрузка VOD Kick: %w", err)
		}
		return ParseVOD(raw, m[1])
	}
	if m := reChannel.FindStringSubmatch(u.Path); m != nil {
		slug := m[1]
		raw, err := opts.Client.GetContext(ctx, "https://kick.com/api/v1/channels/"+slug, hdrs)
		if err != nil {
			return nil, fmt.Errorf("загрузка канала Kick %s: %w", slug, err)
		}
		return ParseChannel(raw, slug)
	}
	return nil, fmt.Errorf("не удалось распознать URL Kick: %s", u)
}

type kickVOD struct {
	UUID       string `json:"uuid"`
	Source     string `json:"source"`
	Livestream struct {
		SessionTitle string  `json:"session_title"`
		Duration     float64 `json:"duration"`
		Thumbnail    string  `json:"thumbnail"`
		Channel      struct {
			Slug string `json:"slug"`
		} `json:"channel"`
	} `json:"livestream"`
}

// ParseVOD разбирает JSON ответа /api/v1/video/{uuid}.
func ParseVOD(data []byte, fallbackID string) (*model.VideoInfo, error) {
	var v kickVOD
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, fmt.Errorf("разбор JSON Kick VOD: %w", err)
	}
	if v.Source == "" {
		return nil, fmt.Errorf("HLS-поток Kick VOD не найден")
	}
	id := v.UUID
	if id == "" {
		id = fallbackID
	}
	title := strings.TrimSpace(v.Livestream.SessionTitle)
	if title == "" {
		title = "Kick VOD " + id
	}
	return &model.VideoInfo{
		ID:         id,
		Title:      title,
		Uploader:   v.Livestream.Channel.Slug,
		Duration:   v.Livestream.Duration / 1000.0,
		Thumbnail:  v.Livestream.Thumbnail,
		URL:        "https://kick.com/video/" + id,
		WebpageURL: "https://kick.com/video/" + id,
		Extractor:  "kick:vod",
		Formats: []model.Format{
			{
				ID:          "hls",
				URL:         v.Source,
				ManifestURL: v.Source,
				Ext:         "mp4",
				Protocol:    "m3u8",
				HasVideo:    true,
				HasAudio:    true,
				Quality:     10720,
				Label:       "HLS VOD",
			},
		},
	}, nil
}

type kickChannel struct {
	Slug        string `json:"slug"`
	PlaybackURL string `json:"playback_url"`
	Livestream  *struct {
		ID           int64  `json:"id"`
		SessionTitle string `json:"session_title"`
		IsLive       bool   `json:"is_live"`
	} `json:"livestream"`
}

// ParseChannel разбирает JSON ответа /api/v1/channels/{slug}.
func ParseChannel(data []byte, fallbackSlug string) (*model.VideoInfo, error) {
	var ch kickChannel
	if err := json.Unmarshal(data, &ch); err != nil {
		return nil, fmt.Errorf("разбор JSON Kick канала: %w", err)
	}
	if ch.PlaybackURL == "" {
		return nil, fmt.Errorf("канал Kick %s сейчас оффлайн", fallbackSlug)
	}
	slug := ch.Slug
	if slug == "" {
		slug = fallbackSlug
	}
	title := slug + " live"
	isLive := true
	if ch.Livestream != nil {
		if ch.Livestream.SessionTitle != "" {
			title = ch.Livestream.SessionTitle
		}
		isLive = ch.Livestream.IsLive
	}
	return &model.VideoInfo{
		ID:         slug,
		Title:      title,
		Uploader:   slug,
		IsLive:     isLive,
		URL:        "https://kick.com/" + slug,
		WebpageURL: "https://kick.com/" + slug,
		Extractor:  "kick:live",
		Formats: []model.Format{
			{
				ID:          "hls-live",
				URL:         ch.PlaybackURL,
				ManifestURL: ch.PlaybackURL,
				Ext:         "mp4",
				Protocol:    "m3u8",
				HasVideo:    true,
				HasAudio:    true,
				Quality:     10720,
				Label:       "HLS Live",
			},
		},
	}, nil
}
