// Package niconico — экстрактор Niconico / NicoVideo (1-to-1 аналог yt_dlp/extractor/niconico.py).
package niconico

import (
	"context"
	"encoding/json"
	"fmt"
	"html"
	"net/url"
	"regexp"

	"github.com/godl/godl/internal/extractor"
	"github.com/godl/godl/internal/model"
)

func init() { extractor.Register(&Extractor{}) }

type Extractor struct{}

func (e *Extractor) Name() string { return "niconico" }

func (e *Extractor) Domains() []string {
	return []string{"nicovideo.jp", "nico.ms"}
}

var (
	reVideoID    = regexp.MustCompile(`(?:watch/|nico\.ms/)((?:sm|nm|so)\d+|\d+)`)
	reAPIData    = regexp.MustCompile(`data-api-data="([^"]+)"`)
	reServerResp = regexp.MustCompile(`<meta[^>]+name="server-response"[^>]+content="([^"]+)"`)
)

func (e *Extractor) Accept(u *url.URL) bool {
	return reVideoID.MatchString(u.String())
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reVideoID.FindStringSubmatch(u.String())
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID видео Niconico из %s", u)
	}
	id := m[1]
	body, err := extractor.DownloadWebpage(ctx, "https://www.nicovideo.jp/watch/"+id, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("загрузка страницы Niconico: %w", err)
	}
	return ParseHTML(body, id)
}

type nicoData struct {
	Video struct {
		ID          string  `json:"id"`
		Title       string  `json:"title"`
		Description string  `json:"description"`
		Duration    float64 `json:"duration"`
		Count       struct {
			View int64 `json:"view"`
			Like int64 `json:"like"`
		} `json:"count"`
		Thumbnail struct {
			URL string `json:"url"`
		} `json:"thumbnail"`
	} `json:"video"`
	Owner struct {
		Nickname string `json:"nickname"`
	} `json:"owner"`
	Media struct {
		Domand struct {
			Videos []struct {
				ID          string `json:"id"`
				Width       int    `json:"width"`
				Height      int    `json:"height"`
				BitRate     int64  `json:"bitRate"`
				IsAvailable bool   `json:"isAvailable"`
			} `json:"videos"`
			AccessRightKey string `json:"accessRightKey"`
		} `json:"domand"`
		Delivery struct {
			Movie struct {
				Session struct {
					URLs []struct {
						URL string `json:"url"`
					} `json:"urls"`
				} `json:"session"`
			} `json:"movie"`
		} `json:"delivery"`
	} `json:"media"`
}

// ParseHTML извлекает метаданные и потоки Niconico из data-api-data или meta[name=server-response].
func ParseHTML(body, fallbackID string) (*model.VideoInfo, error) {
	var rawJSON string
	if m := reAPIData.FindStringSubmatch(body); m != nil {
		rawJSON = html.UnescapeString(m[1])
	} else if m := reServerResp.FindStringSubmatch(body); m != nil {
		rawJSON = html.UnescapeString(m[1])
	}
	if rawJSON == "" {
		return nil, fmt.Errorf("данные Niconico не найдены на странице %s", fallbackID)
	}

	var nd nicoData
	if err := json.Unmarshal([]byte(rawJSON), &nd); err != nil {
		return nil, fmt.Errorf("разбор JSON Niconico: %w", err)
	}
	id := nd.Video.ID
	if id == "" {
		id = fallbackID
	}
	info := &model.VideoInfo{
		ID:          id,
		Title:       nd.Video.Title,
		Description: nd.Video.Description,
		Duration:    nd.Video.Duration,
		ViewCount:   nd.Video.Count.View,
		LikeCount:   nd.Video.Count.Like,
		Uploader:    nd.Owner.Nickname,
		Thumbnail:   nd.Video.Thumbnail.URL,
		URL:         "https://www.nicovideo.jp/watch/" + id,
		WebpageURL:  "https://www.nicovideo.jp/watch/" + id,
		Extractor:   "niconico",
	}

	for i, u := range nd.Media.Delivery.Movie.Session.URLs {
		if u.URL == "" {
			continue
		}
		info.Formats = append(info.Formats, model.Format{
			ID:       fmt.Sprintf("dmc-%d", i),
			URL:      u.URL,
			Ext:      "mp4",
			Protocol: "m3u8",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
			Label:    "DMC HLS",
		})
	}
	if len(info.Formats) == 0 {
		for _, v := range nd.Media.Domand.Videos {
			if !v.IsAvailable {
				continue
			}
			info.Formats = append(info.Formats, model.Format{
				ID:       v.ID,
				URL:      fmt.Sprintf("https://nvapi.nicovideo.jp/v1/watch/%s/access-rights/hls?actionTrackId=godl", id),
				Ext:      "mp4",
				Protocol: "m3u8",
				Width:    v.Width,
				Height:   v.Height,
				TBR:      float64(v.BitRate) / 1000.0,
				HasVideo: true,
				HasAudio: true,
				Quality:  10000 + v.Height,
				Label:    fmt.Sprintf("domand %dp", v.Height),
			})
		}
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("доступные потоки Niconico %s не найдены", id)
	}
	return info, nil
}
