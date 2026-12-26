// Package skyit — экстрактор Sky Italia video.sky.it (1-to-1 аналог yt_dlp/extractor/skyit.py).
package skyit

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

func (e *Extractor) Name() string { return "skyit" }

func (e *Extractor) Domains() []string {
	return []string{"sky.it", "video.sky.it", "tg24.sky.it", "sport.sky.it"}
}

var reSkyItID = regexp.MustCompile(`/video/[^?#]+-(\d{6,})`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reSkyItID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reSkyItID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID Sky Italia из %s", u)
	}
	id := m[1]
	apiURL := "https://apid.sky.it/vdp/v1/getVideoData?caller=sky&id=" + id
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("Sky Italia API: %w", err)
	}
	return ParseVideoJSON(raw, id, u.String())
}

type skyitResp struct {
	AssetID   json.Number `json:"asset_id"`
	Title     string      `json:"title"`
	ShortDesc string      `json:"short_desc"`
	Duration  float64     `json:"duration_sec"`
	Thumb     string      `json:"video_still"`
	HLSURL    string      `json:"streaming_url"`
	MP4URL    string      `json:"web_hd_url"`
}

// ParseVideoJSON разбирает JSON видео Sky Italia.
func ParseVideoJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var resp skyitResp
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("разбор JSON Sky Italia: %w", err)
	}
	id := resp.AssetID.String()
	if id == "" {
		id = fallbackID
	}
	info := &model.VideoInfo{
		ID:          id,
		Title:       resp.Title,
		Description: resp.ShortDesc,
		Duration:    resp.Duration,
		Thumbnail:   resp.Thumb,
		Uploader:    "Sky Italia",
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "skyit",
	}
	if resp.HLSURL != "" {
		info.Formats = append(info.Formats, model.Format{
			ID:       "hls",
			URL:      resp.HLSURL,
			Ext:      "mp4",
			Protocol: "m3u8",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	if resp.MP4URL != "" {
		info.Formats = append(info.Formats, model.Format{
			ID:       "mp4-hd",
			URL:      resp.MP4URL,
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки Sky Italia %s не найдены", id)
	}
	return info, nil
}
