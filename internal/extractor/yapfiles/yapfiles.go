// Package yapfiles — экстрактор YapFiles yapfiles.ru (1-to-1 аналог yt_dlp/extractor/yapfiles.py).
package yapfiles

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

func (e *Extractor) Name() string { return "yapfiles" }

func (e *Extractor) Domains() []string {
	return []string{"yapfiles.ru", "www.yapfiles.ru"}
}

var reYapID = regexp.MustCompile(`/(?:show|get_player)/(\d+)/|v=([A-Za-z0-9_-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reYapID.MatchString(u.Path) || reYapID.MatchString(u.RawQuery)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reYapID.FindStringSubmatch(u.Path + "?" + u.RawQuery)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID YapFiles из %s", u)
	}
	id := m[1]
	if id == "" {
		id = m[2]
	}
	apiURL := "https://www.yapfiles.ru/get_player/?v=" + id + "&format=json"
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("YapFiles API: %w", err)
	}
	return ParsePlayerJSON(raw, id, u.String())
}

type yapResp struct {
	Player struct {
		Title    string  `json:"title"`
		Duration float64 `json:"length"`
		Poster   string  `json:"poster"`
		Playlist []struct {
			File string `json:"file"`
			HD   string `json:"hd"`
		} `json:"playlist"`
	} `json:"player"`
}

// ParsePlayerJSON разбирает JSON плеера YapFiles.
func ParsePlayerJSON(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	var resp yapResp
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("разбор JSON YapFiles: %w", err)
	}
	info := &model.VideoInfo{
		ID:         id,
		Title:      resp.Player.Title,
		Duration:   resp.Player.Duration,
		Thumbnail:  resp.Player.Poster,
		Uploader:   "YapFiles",
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "yapfiles",
	}
	for _, item := range resp.Player.Playlist {
		if item.HD != "" {
			info.Formats = append(info.Formats, model.Format{
				ID:       "hd",
				URL:      item.HD,
				Ext:      "mp4",
				Protocol: "https",
				HasVideo: true,
				HasAudio: true,
				Quality:  10720,
			})
		}
		if item.File != "" {
			info.Formats = append(info.Formats, model.Format{
				ID:       "sd",
				URL:      item.File,
				Ext:      "mp4",
				Protocol: "https",
				HasVideo: true,
				HasAudio: true,
				Quality:  10480,
			})
		}
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки YapFiles %s не найдены", id)
	}
	return info, nil
}
