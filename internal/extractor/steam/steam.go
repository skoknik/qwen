// Package steam — экстрактор Steam Store / Community (1-to-1 аналог yt_dlp/extractor/steam.py).
package steam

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

func (e *Extractor) Name() string { return "steam" }

func (e *Extractor) Domains() []string {
	return []string{"store.steampowered.com", "steamcommunity.com"}
}

var (
	reSteamApp       = regexp.MustCompile(`/(?:app|agecheck/app)/(\d+)`)
	reSteamBroadcast = regexp.MustCompile(`/broadcast/watch/(\d+)`)
)

func (e *Extractor) Accept(u *url.URL) bool {
	return reSteamApp.MatchString(u.Path) || reSteamBroadcast.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	if m := reSteamApp.FindStringSubmatch(u.Path); m != nil {
		appID := m[1]
		apiURL := "https://store.steampowered.com/api/appdetails?appids=" + appID
		raw, err := opts.Client.GetContext(ctx, apiURL, nil)
		if err != nil {
			return nil, fmt.Errorf("Steam appdetails API: %w", err)
		}
		return ParseAppDetails(raw, appID, u.String())
	}
	if m := reSteamBroadcast.FindStringSubmatch(u.Path); m != nil {
		sid := m[1]
		apiURL := "https://steamcommunity.com/broadcast/getbroadcastmpd/?steamid=" + sid
		raw, err := opts.Client.GetContext(ctx, apiURL, nil)
		if err != nil {
			return nil, fmt.Errorf("Steam Broadcast API: %w", err)
		}
		return ParseBroadcastJSON(raw, sid, u.String())
	}
	return nil, fmt.Errorf("не удалось распознать URL Steam: %s", u)
}

type steamAppEntry struct {
	Success bool `json:"success"`
	Data    struct {
		Name   string `json:"name"`
		Movies []struct {
			ID        int               `json:"id"`
			Name      string            `json:"name"`
			Thumbnail string            `json:"thumbnail"`
			MP4       map[string]string `json:"mp4"`
			WebM      map[string]string `json:"webm"`
			HLS       string            `json:"hls_h264"`
			DASH      string            `json:"dash_h264"`
		} `json:"movies"`
	} `json:"data"`
}

// ParseAppDetails разбирает ответ store.steampowered.com/api/appdetails?appids=<id>.
func ParseAppDetails(data []byte, appID, pageURL string) (*model.VideoInfo, error) {
	var m map[string]steamAppEntry
	if err := json.Unmarshal(data, &m); err != nil {
		return nil, fmt.Errorf("разбор JSON Steam: %w", err)
	}
	entry, ok := m[appID]
	if !ok || !entry.Success || len(entry.Data.Movies) == 0 {
		return nil, fmt.Errorf("трейлеры Steam для app %s не найдены", appID)
	}
	mv := entry.Data.Movies[0]
	info := &model.VideoInfo{
		ID:         fmt.Sprintf("%d", mv.ID),
		Title:      mv.Name,
		Uploader:   entry.Data.Name,
		Thumbnail:  mv.Thumbnail,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "steam",
	}
	if mv.HLS != "" {
		info.Formats = append(info.Formats, model.Format{
			ID:       "hls",
			URL:      mv.HLS,
			Ext:      "mp4",
			Protocol: "m3u8",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	if mv.DASH != "" {
		info.Formats = append(info.Formats, model.Format{
			ID:       "dash",
			URL:      mv.DASH,
			Ext:      "mp4",
			Protocol: "dash",
			HasVideo: true,
			HasAudio: true,
			Quality:  11000,
		})
	}
	for q, link := range mv.MP4 {
		h := 480
		if q == "max" {
			h = 1080
		}
		info.Formats = append(info.Formats, model.Format{
			ID:       "mp4-" + q,
			URL:      link,
			Ext:      "mp4",
			Protocol: "https",
			Height:   h,
			HasVideo: true,
			HasAudio: true,
			Quality:  10000 + h,
		})
	}
	for q, link := range mv.WebM {
		h := 480
		if q == "max" {
			h = 1080
		}
		info.Formats = append(info.Formats, model.Format{
			ID:       "webm-" + q,
			URL:      link,
			Ext:      "webm",
			Protocol: "https",
			Height:   h,
			HasVideo: true,
			HasAudio: true,
			Quality:  9000 + h,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки Steam для app %s не найдены", appID)
	}
	return info, nil
}

// ParseBroadcastJSON разбирает ответ steamcommunity.com/broadcast/getbroadcastmpd/.
func ParseBroadcastJSON(data []byte, steamID, pageURL string) (*model.VideoInfo, error) {
	var b struct {
		URL  string `json:"url"`
		HLS  string `json:"hls_url"`
	}
	if err := json.Unmarshal(data, &b); err != nil {
		return nil, fmt.Errorf("разбор JSON Steam Broadcast: %w", err)
	}
	info := &model.VideoInfo{
		ID:         steamID,
		Title:      "Steam Broadcast " + steamID,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "steam",
	}
	if b.HLS != "" {
		info.Formats = append(info.Formats, model.Format{
			ID:       "hls",
			URL:      b.HLS,
			Ext:      "mp4",
			Protocol: "m3u8",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	if b.URL != "" {
		info.Formats = append(info.Formats, model.Format{
			ID:       "dash",
			URL:      b.URL,
			Ext:      "mp4",
			Protocol: "dash",
			HasVideo: true,
			HasAudio: true,
			Quality:  11000,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("трансляция Steam %s не активна", steamID)
	}
	return info, nil
}
