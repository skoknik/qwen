// Package cammodels — экстрактор CamModels cammodels.com (1-to-1 аналог yt_dlp/extractor/cammodels.py).
package cammodels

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

func (e *Extractor) Name() string { return "cammodels" }

func (e *Extractor) Domains() []string {
	return []string{"cammodels.com", "www.cammodels.com"}
}

var reCamModelsRoom = regexp.MustCompile(`/cam/([A-Za-z0-9_-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reCamModelsRoom.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "cammodels"
	if m := reCamModelsRoom.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := fmt.Sprintf("https://www.cammodels.com/api/v1/rooms/%s", url.PathEscape(id))
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("CamModels: %w", err)
	}
	return ParseRoomJSON(raw, id, u.String())
}

type camModelsRoom struct {
	DisplayName string `json:"displayName"`
	HLSURL      string `json:"hlsUrl"`
	Status      string `json:"status"`
}

// ParseRoomJSON разбирает JSON-данные прямой трансляции CamModels.
func ParseRoomJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var r camModelsRoom
	if err := json.Unmarshal([]byte(raw), &r); err != nil {
		return nil, fmt.Errorf("разбор JSON CamModels: %w", err)
	}
	if strings.TrimSpace(r.HLSURL) == "" {
		return nil, fmt.Errorf("поток CamModels %s не найден", id)
	}
	title := strings.TrimSpace(r.DisplayName)
	if title == "" {
		title = id
	}
	return &model.VideoInfo{
		ID:         id,
		Title:      title,
		Uploader:   id,
		AgeLimit:   18,
		IsLive:     strings.EqualFold(r.Status, "online") || r.Status == "",
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "cammodels",
		Formats: []model.Format{{
			ID:       "cammodels-hls",
			URL:      r.HLSURL,
			Ext:      "m3u8",
			Protocol: "m3u8_native",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		}},
	}, nil
}
