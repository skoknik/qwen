// Package telewebion — экстрактор Telewebion (Иран) telewebion.com (1-to-1 аналог yt_dlp/extractor/telewebion.py).
package telewebion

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

func (e *Extractor) Name() string { return "telewebion" }

func (e *Extractor) Domains() []string {
	return []string{"telewebion.com", "www.telewebion.com"}
}

var reTelewebionID = regexp.MustCompile(`/episode/(?:0x)?([0-9a-fA-F]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reTelewebionID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reTelewebionID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID эпизода Telewebion из %s", u)
	}
	apiURL := "https://gateway.telewebion.com/kandoo/episode/getEpisodeDetail/?EpisodeId=" + m[1]
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("Telewebion API: %w", err)
	}
	return ParseEpisodeJSON(raw, m[1], u.String())
}

type telewebionResp struct {
	Data struct {
		ID           string  `json:"id"`
		Title        string  `json:"title"`
		Description  string  `json:"description"`
		Duration     float64 `json:"duration"`
		PicturePath  string  `json:"picture_path"`
		ChannelTitle string  `json:"channel_title"`
		FilePath     string  `json:"file_path"`
		HLSURL       string  `json:"hls_url"`
	} `json:"data"`
}

// ParseEpisodeJSON разбирает JSON эпизода Telewebion.
func ParseEpisodeJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var resp telewebionResp
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("разбор JSON Telewebion: %w", err)
	}
	d := resp.Data
	id := d.ID
	if id == "" {
		id = fallbackID
	}
	uploader := d.ChannelTitle
	if uploader == "" {
		uploader = "Telewebion"
	}
	info := &model.VideoInfo{
		ID:          id,
		Title:       d.Title,
		Description: d.Description,
		Duration:    d.Duration,
		Thumbnail:   d.PicturePath,
		Uploader:    uploader,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "telewebion",
	}
	if d.HLSURL != "" {
		info.Formats = append(info.Formats, model.Format{
			ID: "hls", URL: d.HLSURL, ManifestURL: d.HLSURL,
			Ext: "mp4", Protocol: "m3u8", HasVideo: true, HasAudio: true, Quality: 10800,
		})
	}
	if d.FilePath != "" {
		info.Formats = append(info.Formats, model.Format{
			ID: "mp4", URL: d.FilePath,
			Ext: "mp4", Protocol: "https", HasVideo: true, HasAudio: true, Quality: 10720,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки Telewebion %s не найдены", id)
	}
	return info, nil
}
