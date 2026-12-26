// Package smotrim — экстрактор Смотрим / ВГТРК smotrim.ru (1-to-1 аналог yt_dlp/extractor/smotrim.py).
package smotrim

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

func (e *Extractor) Name() string { return "smotrim" }

func (e *Extractor) Domains() []string {
	return []string{"smotrim.ru", "player.smotrim.ru", "vgtrk.com"}
}

var reSmotrimID = regexp.MustCompile(`/(?:video|audio|live|article|brand)/(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reSmotrimID.MatchString(u.Path) || u.Query().Get("id") != ""
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := u.Query().Get("id")
	if id == "" {
		if m := reSmotrimID.FindStringSubmatch(u.Path); m != nil {
			id = m[1]
		}
	}
	if id == "" {
		return nil, fmt.Errorf("не удалось извлечь ID smotrim.ru из %s", u)
	}
	apiURL := "https://player.smotrim.ru/iframe/datavideo/id/" + id + "/sid/smotrim"
	raw, err := opts.Client.GetContext(ctx, apiURL, map[string]string{"Referer": "https://smotrim.ru/"})
	if err != nil {
		return nil, fmt.Errorf("API smotrim.ru: %w", err)
	}
	return ParseDataVideo(raw, id, u.String())
}

type smotrimResp struct {
	Data struct {
		Playlist struct {
			Medialist []struct {
				ID       int    `json:"id"`
				Title    string `json:"title"`
				Anons    string `json:"anons"`
				Picture  string `json:"picture"`
				Duration int    `json:"duration"`
				Sources  struct {
					M3U8 struct {
						Auto string `json:"auto"`
					} `json:"m3u8"`
					MP4 map[string]string `json:"mp4"`
				} `json:"sources"`
			} `json:"medialist"`
		} `json:"playlist"`
	} `json:"data"`
}

// ParseDataVideo разбирает JSON-ответ player.smotrim.ru/iframe/datavideo.
func ParseDataVideo(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var resp smotrimResp
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("разбор JSON smotrim.ru: %w", err)
	}
	if len(resp.Data.Playlist.Medialist) == 0 {
		return nil, fmt.Errorf("пустой medialist smotrim.ru для %s", fallbackID)
	}
	m := resp.Data.Playlist.Medialist[0]
	id := fallbackID
	if m.ID > 0 {
		id = fmt.Sprintf("%d", m.ID)
	}
	info := &model.VideoInfo{
		ID:          id,
		Title:       m.Title,
		Description: m.Anons,
		Thumbnail:   m.Picture,
		Duration:    float64(m.Duration),
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "smotrim",
	}
	if m.Sources.M3U8.Auto != "" {
		info.Formats = append(info.Formats, model.Format{
			ID:       "hls-auto",
			URL:      m.Sources.M3U8.Auto,
			Ext:      "mp4",
			Protocol: "m3u8",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		})
	}
	for res, link := range m.Sources.MP4 {
		if link == "" {
			continue
		}
		info.Formats = append(info.Formats, model.Format{
			ID:       "mp4-" + res,
			URL:      link,
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10480,
			Label:    res,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки smotrim.ru %s не найдены", id)
	}
	return info, nil
}
