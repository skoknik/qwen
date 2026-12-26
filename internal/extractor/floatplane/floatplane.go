// Package floatplane — экстрактор Floatplane floatplane.com (1-to-1 аналог yt_dlp/extractor/floatplane.py).
package floatplane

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

func (e *Extractor) Name() string { return "floatplane" }

func (e *Extractor) Domains() []string {
	return []string{"floatplane.com", "www.floatplane.com"}
}

var reFloatplanePost = regexp.MustCompile(`/post/([a-zA-Z0-9_-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reFloatplanePost.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reFloatplanePost.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID поста Floatplane из %s", u)
	}
	postID := m[1]
	postURL := "https://www.floatplane.com/api/v3/content/post?id=" + url.QueryEscape(postID)
	postRaw, err := opts.Client.GetContext(ctx, postURL, nil)
	if err != nil {
		return nil, fmt.Errorf("Floatplane post API: %w", err)
	}
	info, videoID, err := ParsePostJSON(postRaw, postID, u.String())
	if err != nil {
		return nil, err
	}
	if videoID != "" {
		delURL := "https://www.floatplane.com/api/v2/cdn/delivery?type=vod&guid=" + url.QueryEscape(videoID)
		delRaw, err := opts.Client.GetContext(ctx, delURL, nil)
		if err == nil {
			_ = AppendDeliveryFormats(info, delRaw)
		}
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки Floatplane %s не найдены (требуется авторизация)", postID)
	}
	return info, nil
}

type floatplanePost struct {
	ID      string `json:"id"`
	Title   string `json:"title"`
	Text    string `json:"text"`
	Creator struct {
		Title string `json:"title"`
	} `json:"creator"`
	Thumbnail struct {
		Path string `json:"path"`
	} `json:"thumbnail"`
	VideoAttachments []struct {
		ID       string  `json:"id"`
		Title    string  `json:"title"`
		Duration float64 `json:"duration"`
	} `json:"videoAttachments"`
}

// ParsePostJSON разбирает JSON api/v3/content/post Floatplane и возвращает VideoInfo + GUID видео-вложения.
func ParsePostJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, string, error) {
	var post floatplanePost
	if err := json.Unmarshal(data, &post); err != nil {
		return nil, "", fmt.Errorf("разбор JSON поста Floatplane: %w", err)
	}
	id := post.ID
	if id == "" {
		id = fallbackID
	}
	var videoID string
	var duration float64
	if len(post.VideoAttachments) > 0 {
		videoID = post.VideoAttachments[0].ID
		duration = post.VideoAttachments[0].Duration
	}
	info := &model.VideoInfo{
		ID:          id,
		Title:       post.Title,
		Description: post.Text,
		Uploader:    post.Creator.Title,
		Duration:    duration,
		Thumbnail:   post.Thumbnail.Path,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "floatplane",
	}
	return info, videoID, nil
}

type floatplaneDelivery struct {
	CDN      string `json:"cdn"`
	Resource struct {
		URI  string `json:"uri"`
		Data struct {
			QualityLevels []struct {
				Name   string `json:"name"`
				Width  int    `json:"width"`
				Height int    `json:"height"`
				Label  string `json:"label"`
			} `json:"qualityLevels"`
			QualityLevelParams map[string]struct {
				Two string `json:"2"`
				Four string `json:"4"`
			} `json:"qualityLevelParams"`
		} `json:"data"`
	} `json:"resource"`
}

// AppendDeliveryFormats добавляет VOD-форматы из ответа api/v2/cdn/delivery Floatplane.
func AppendDeliveryFormats(info *model.VideoInfo, data []byte) error {
	var del floatplaneDelivery
	if err := json.Unmarshal(data, &del); err != nil {
		return fmt.Errorf("разбор JSON доставки Floatplane: %w", err)
	}
	if del.CDN == "" || del.Resource.URI == "" {
		return fmt.Errorf("пустой CDN Floatplane")
	}
	baseURL := del.CDN + del.Resource.URI
	if len(del.Resource.Data.QualityLevels) == 0 {
		info.Formats = append(info.Formats, model.Format{
			ID:       "hls",
			URL:      baseURL,
			Ext:      "mp4",
			Protocol: "m3u8",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
		return nil
	}
	for _, ql := range del.Resource.Data.QualityLevels {
		q := 10000 + ql.Height
		if ql.Height == 0 {
			q = 10720
		}
		info.Formats = append(info.Formats, model.Format{
			ID:       ql.Name,
			Label:    ql.Label,
			URL:      baseURL,
			Ext:      "mp4",
			Protocol: "m3u8",
			Width:    ql.Width,
			Height:   ql.Height,
			HasVideo: true,
			HasAudio: true,
			Quality:  q,
		})
	}
	return nil
}
