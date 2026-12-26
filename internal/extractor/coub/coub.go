// Package coub — экстрактор Coub (1-to-1 аналог yt_dlp/extractor/coub.py).
package coub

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

func (e *Extractor) Name() string { return "coub" }

func (e *Extractor) Domains() []string {
	return []string{"coub.com"}
}

var reCoubID = regexp.MustCompile(`^/(?:view|embed)/([A-Za-z0-9]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reCoubID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reCoubID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID Coub из %s", u)
	}
	id := m[1]
	raw, err := opts.Client.GetContext(ctx, "https://coub.com/api/v2/coubs/"+id+".json", nil)
	if err != nil {
		return nil, fmt.Errorf("Coub API: %w", err)
	}
	return ParseAPI(raw, id)
}

type coubResp struct {
	Permalink    string  `json:"permalink"`
	Title        string  `json:"title"`
	Duration     float64 `json:"duration"`
	ViewsCount   int64   `json:"views_count"`
	LikesCount   int64   `json:"likes_count"`
	Picture      string  `json:"picture"`
	Channel      struct {
		Title string `json:"title"`
	} `json:"channel"`
	FileVersions struct {
		HTML5 struct {
			Video map[string]struct {
				URL  string `json:"url"`
				Size int64  `json:"size"`
			} `json:"video"`
			Audio map[string]struct {
				URL  string `json:"url"`
				Size int64  `json:"size"`
			} `json:"audio"`
		} `json:"html5"`
		Share struct {
			Default string `json:"default"`
		} `json:"share"`
	} `json:"file_versions"`
}

// ParseAPI разбирает JSON ответа coub.com/api/v2/coubs/{id}.json.
func ParseAPI(data []byte, fallbackID string) (*model.VideoInfo, error) {
	var cr coubResp
	if err := json.Unmarshal(data, &cr); err != nil {
		return nil, fmt.Errorf("разбор JSON Coub: %w", err)
	}
	id := cr.Permalink
	if id == "" {
		id = fallbackID
	}
	info := &model.VideoInfo{
		ID:         id,
		Title:      cr.Title,
		Duration:   cr.Duration,
		ViewCount:  cr.ViewsCount,
		LikeCount:  cr.LikesCount,
		Uploader:   cr.Channel.Title,
		Thumbnail:  cr.Picture,
		URL:        "https://coub.com/view/" + id,
		WebpageURL: "https://coub.com/view/" + id,
		Extractor:  "coub",
	}

	if cr.FileVersions.Share.Default != "" {
		info.Formats = append(info.Formats, model.Format{
			ID:       "share-mp4",
			URL:      cr.FileVersions.Share.Default,
			Ext:      "mp4",
			VCodec:   "h264",
			ACodec:   "aac",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
			Label:    "share combined",
		})
	}
	for q, v := range cr.FileVersions.HTML5.Video {
		if v.URL == "" {
			continue
		}
		h := 480
		if q == "high" || q == "higher" {
			h = 720
		}
		info.Formats = append(info.Formats, model.Format{
			ID:         "html5-video-" + q,
			URL:        v.URL,
			Ext:        "mp4",
			VCodec:     "h264",
			ACodec:     "none",
			Protocol:   "https",
			Height:     h,
			Filesize:   v.Size,
			HasVideo:   true,
			HasAudio:   false,
			IsAdaptive: true,
			Quality:    10000 + h,
			Label:      "video " + q,
		})
	}
	for q, a := range cr.FileVersions.HTML5.Audio {
		if a.URL == "" {
			continue
		}
		info.Formats = append(info.Formats, model.Format{
			ID:         "html5-audio-" + q,
			URL:        a.URL,
			Ext:        "mp3",
			VCodec:     "none",
			ACodec:     "mp3",
			Protocol:   "https",
			Filesize:   a.Size,
			HasVideo:   false,
			HasAudio:   true,
			IsAdaptive: true,
			Quality:    128,
			Label:      "audio " + q,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки Coub %s не найдены", id)
	}
	return info, nil
}
