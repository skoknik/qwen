// Package stripchat — экстрактор HLS-трансляций Stripchat (1-to-1 аналог yt_dlp/extractor/stripchat.py).
package stripchat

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

func (e *Extractor) Name() string { return "stripchat" }

func (e *Extractor) Domains() []string {
	return []string{"stripchat.com", "www.stripchat.com"}
}

var reStripchatUser = regexp.MustCompile(`^/([A-Za-z0-9_-]+)/?$`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reStripchatUser.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reStripchatUser.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь имя канала Stripchat из %s", u)
	}
	user := m[1]
	apiURL := "https://stripchat.com/api/front/v2/models/username/" + user + "/cam"
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("Stripchat API: %w", err)
	}
	return ParseCamJSON(raw, user, u.String())
}

type stripchatResp struct {
	User struct {
		User struct {
			ID       json.Number `json:"id"`
			Username string      `json:"username"`
			Status   string      `json:"status"`
		} `json:"user"`
	} `json:"user"`
	Cam struct {
		StreamName string `json:"streamName"`
		ViewServers struct {
			FlashphonerHLS string `json:"flashphoner-hls"`
		} `json:"viewServers"`
	} `json:"cam"`
}

// ParseCamJSON разбирает JSON ответа Stripchat cam API.
func ParseCamJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var resp stripchatResp
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("разбор JSON Stripchat: %w", err)
	}
	user := resp.User.User.Username
	if user == "" {
		user = fallbackID
	}
	stream := resp.Cam.StreamName
	host := resp.Cam.ViewServers.FlashphonerHLS
	if stream == "" || host == "" {
		return nil, fmt.Errorf("поток Stripchat %s не активен", user)
	}
	hlsURL := fmt.Sprintf("https://edge-hls.doppiocdn.com/hls/%s/master/%s_auto.m3u8", stream, stream)
	return &model.VideoInfo{
		ID:         user,
		Title:      user,
		Uploader:   user,
		IsLive:     true,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "stripchat",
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
