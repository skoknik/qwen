// Package bongacams — экстрактор HLS-трансляций BongaCams (1-to-1 аналог yt_dlp/extractor/bongacams.py).
package bongacams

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

func (e *Extractor) Name() string { return "bongacams" }

func (e *Extractor) Domains() []string {
	return []string{"bongacams.com", "www.bongacams.com", "en.bongacams.com"}
}

var reBongaUser = regexp.MustCompile(`^/([A-Za-z0-9_-]+)/?$`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reBongaUser.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reBongaUser.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь имя канала BongaCams из %s", u)
	}
	user := m[1]
	apiURL := "https://bongacams.com/tools/amf.php?method=getRoomData&args[]=" + url.QueryEscape(user)
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("BongaCams API: %w", err)
	}
	return ParseRoomJSON(raw, user, u.String())
}

type bongaRoom struct {
	Status    string `json:"status"`
	LocalData struct {
		VideoServerURL string `json:"videoServerUrl"`
	} `json:"localData"`
	PerformerData struct {
		Username    string `json:"username"`
		DisplayName string `json:"displayName"`
	} `json:"performerData"`
}

// ParseRoomJSON разбирает ответ getRoomData BongaCams.
func ParseRoomJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var resp bongaRoom
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("разбор JSON BongaCams: %w", err)
	}
	user := resp.PerformerData.Username
	if user == "" {
		user = fallbackID
	}
	if resp.LocalData.VideoServerURL == "" {
		return nil, fmt.Errorf("поток BongaCams %s не активен", user)
	}
	srv := resp.LocalData.VideoServerURL
	if len(srv) >= 2 && srv[:2] == "//" {
		srv = "https:" + srv
	}
	hlsURL := fmt.Sprintf("%s/hls/stream_%s/playlist.m3u8", srv, user)
	title := resp.PerformerData.DisplayName
	if title == "" {
		title = user
	}
	return &model.VideoInfo{
		ID:         user,
		Title:      title,
		Uploader:   user,
		IsLive:     true,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "bongacams",
		Formats: []model.Format{{
			ID:       "hls",
			URL:      hlsURL,
			Ext:      "mp4",
			Protocol: "m3u8",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		}},
	}, nil
}
