// Package khanacademy — экстрактор Khan Academy khanacademy.org (1-to-1 аналог yt_dlp/extractor/khanacademy.py).
package khanacademy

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

func (e *Extractor) Name() string { return "khanacademy" }

func (e *Extractor) Domains() []string {
	return []string{"khanacademy.org", "www.khanacademy.org"}
}

var reKhanVideo = regexp.MustCompile(`/v/([a-zA-Z0-9_-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reKhanVideo.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reKhanVideo.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь slug Khan Academy из %s", u)
	}
	slug := m[1]
	apiURL := "https://www.khanacademy.org/api/v1/videos/" + url.PathEscape(slug)
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("Khan Academy API: %w", err)
	}
	return ParseVideoJSON(raw, slug, u.String())
}

type khanVideo struct {
	ReadableID   string  `json:"readable_id"`
	YoutubeID    string  `json:"youtube_id"`
	Title        string  `json:"title"`
	Description  string  `json:"description"`
	Duration     float64 `json:"duration"`
	AuthorNames  []string `json:"author_names"`
	ImageURL     string  `json:"image_url"`
	DownloadURLs struct {
		MP4    string `json:"mp4"`
		MP4Low string `json:"mp4-low"`
		M3U8   string `json:"m3u8"`
	} `json:"download_urls"`
}

// ParseVideoJSON разбирает JSON api/v1/videos/<slug> Khan Academy.
func ParseVideoJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var v khanVideo
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, fmt.Errorf("разбор JSON Khan Academy: %w", err)
	}
	id := v.ReadableID
	if id == "" {
		id = fallbackID
	}
	uploader := "Khan Academy"
	if len(v.AuthorNames) > 0 && v.AuthorNames[0] != "" {
		uploader = v.AuthorNames[0]
	}
	info := &model.VideoInfo{
		ID:          id,
		Title:       v.Title,
		Description: v.Description,
		Uploader:    uploader,
		Duration:    v.Duration,
		Thumbnail:   v.ImageURL,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "khanacademy",
	}
	if v.DownloadURLs.MP4 != "" {
		info.Formats = append(info.Formats, model.Format{
			ID:       "mp4",
			URL:      v.DownloadURLs.MP4,
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		})
	}
	if v.DownloadURLs.MP4Low != "" {
		info.Formats = append(info.Formats, model.Format{
			ID:       "mp4-low",
			URL:      v.DownloadURLs.MP4Low,
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10360,
		})
	}
	if v.DownloadURLs.M3U8 != "" {
		info.Formats = append(info.Formats, model.Format{
			ID:       "hls",
			URL:      v.DownloadURLs.M3U8,
			Ext:      "mp4",
			Protocol: "m3u8",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	if len(info.Formats) == 0 && v.YoutubeID != "" {
		info.Formats = append(info.Formats, model.Format{
			ID:       "youtube",
			URL:      "https://www.youtube.com/watch?v=" + v.YoutubeID,
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки Khan Academy %s не найдены", id)
	}
	return info, nil
}
