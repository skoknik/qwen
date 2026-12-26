// Package hidive — экстрактор HIDIVE hidive.com (1-to-1 аналог yt_dlp/extractor/hidive.py).
package hidive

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

func (e *Extractor) Name() string { return "hidive" }

func (e *Extractor) Domains() []string {
	return []string{"hidive.com", "www.hidive.com"}
}

var reHiDiveID = regexp.MustCompile(`/video/(\d+)|/stream/([^/]+)/([^/?#]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reHiDiveID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := ""
	if m := reHiDiveID.FindStringSubmatch(u.Path); m != nil {
		if m[1] != "" {
			id = m[1]
		} else {
			id = m[2] + "-" + m[3]
		}
	}
	if id == "" {
		return nil, fmt.Errorf("не удалось извлечь ID HIDIVE из %s", u)
	}
	apiURL := "https://dce-frontoffice.imggaming.com/api/v4/vod/" + url.PathEscape(id)
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("HIDIVE API: %w", err)
	}
	return ParseVODJSON(raw, id, u.String())
}

type hidiveVOD struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	Duration    int    `json:"duration"`
	PlayerURL   string `json:"playerUrlCallback"`
	HLSURL      string `json:"hlsUrl"`
}

// ParseVODJSON разбирает JSON HIDIVE VOD API.
func ParseVODJSON(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	var v hidiveVOD
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, fmt.Errorf("разбор JSON HIDIVE: %w", err)
	}
	stream := v.HLSURL
	if stream == "" {
		stream = v.PlayerURL
	}
	if stream == "" {
		return nil, fmt.Errorf("поток HIDIVE %s не найден", id)
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       v.Title,
		Description: v.Description,
		Duration:    float64(v.Duration),
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "hidive",
		Formats: []model.Format{{
			ID:       "hidive-hls",
			URL:      stream,
			Ext:      "mp4",
			Protocol: "m3u8",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		}},
	}, nil
}
