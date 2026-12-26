// Package cam4 — экстрактор HLS-трансляций CAM4 (1-to-1 аналог yt_dlp/extractor/cam4.py).
package cam4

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

func (e *Extractor) Name() string { return "cam4" }

func (e *Extractor) Domains() []string {
	return []string{"cam4.com", "www.cam4.com"}
}

var reCam4User = regexp.MustCompile(`^/([A-Za-z0-9_-]+)/?$`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reCam4User.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reCam4User.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь имя канала CAM4 из %s", u)
	}
	user := m[1]
	apiURL := "https://www.cam4.com/rest/v1.0/profile/" + user + "/streamInfo"
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("CAM4 API: %w", err)
	}
	return ParseStreamInfoJSON(raw, user, u.String())
}

type cam4Resp struct {
	Username   string `json:"username"`
	CanUseCDN  bool   `json:"canUseCDN"`
	CDNURL     string `json:"cdnURL"`
	StatusNote string `json:"statusMessage"`
}

// ParseStreamInfoJSON разбирает streamInfo JSON CAM4.
func ParseStreamInfoJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var resp cam4Resp
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("разбор JSON CAM4: %w", err)
	}
	id := resp.Username
	if id == "" {
		id = fallbackID
	}
	if resp.CDNURL == "" {
		return nil, fmt.Errorf("поток CAM4 %s не активен", id)
	}
	title := resp.StatusNote
	if title == "" {
		title = id
	}
	return &model.VideoInfo{
		ID:         id,
		Title:      title,
		Uploader:   id,
		IsLive:     true,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "cam4",
		Formats: []model.Format{{
			ID:       "hls",
			URL:      resp.CDNURL,
			Ext:      "mp4",
			Protocol: "m3u8",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		}},
	}, nil
}
