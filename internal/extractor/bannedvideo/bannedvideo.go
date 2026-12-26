// Package bannedvideo — экстрактор Banned.video (1-to-1 аналог yt_dlp/extractor/bannedvideo.py).
package bannedvideo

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

func (e *Extractor) Name() string { return "bannedvideo" }

func (e *Extractor) Domains() []string {
	return []string{"banned.video", "www.banned.video"}
}

var reBannedID = regexp.MustCompile(`id=([0-9a-f]{24})`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reBannedID.MatchString(u.RawQuery)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reBannedID.FindStringSubmatch(u.RawQuery)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID Banned.video из %s", u)
	}
	id := m[1]
	apiURL := "https://api.banned.video/graphql?operationName=GetVideo&id=" + id
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("Banned.video API: %w", err)
	}
	return ParseGraphQLJSON(raw, id, u.String())
}

type bannedResp struct {
	Data struct {
		GetVideo struct {
			ID          string  `json:"_id"`
			Title       string  `json:"title"`
			Summary     string  `json:"summary"`
			Duration    float64 `json:"videoDuration"`
			Poster      string  `json:"largeImage"`
			StreamURL   string  `json:"streamUrl"`
			DirectURL   string  `json:"directUrl"`
			Channel     struct {
				Title string `json:"title"`
			} `json:"channel"`
		} `json:"getVideo"`
	} `json:"data"`
}

// ParseGraphQLJSON разбирает GraphQL JSON Banned.video.
func ParseGraphQLJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var resp bannedResp
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("разбор JSON Banned.video: %w", err)
	}
	v := resp.Data.GetVideo
	id := v.ID
	if id == "" {
		id = fallbackID
	}
	info := &model.VideoInfo{
		ID:          id,
		Title:       v.Title,
		Description: v.Summary,
		Duration:    v.Duration,
		Thumbnail:   v.Poster,
		Uploader:    v.Channel.Title,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "bannedvideo",
	}
	if v.StreamURL != "" {
		info.Formats = append(info.Formats, model.Format{
			ID:       "hls",
			URL:      v.StreamURL,
			Ext:      "mp4",
			Protocol: "m3u8",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	if v.DirectURL != "" {
		info.Formats = append(info.Formats, model.Format{
			ID:       "mp4",
			URL:      v.DirectURL,
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки Banned.video %s не найдены", id)
	}
	return info, nil
}
