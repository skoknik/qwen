// Package tiktok — экстрактор TikTok (1-to-1 аналог yt_dlp/extractor/tiktok.py).
package tiktok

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

func (e *Extractor) Name() string { return "tiktok" }

func (e *Extractor) Domains() []string {
	return []string{"tiktok.com", "vm.tiktok.com", "vt.tiktok.com", "m.tiktok.com"}
}

var (
	reVideoID     = regexp.MustCompile(`/(?:video|photo)/(\d+)`)
	reRehydration = regexp.MustCompile(`<script[^>]+id="__UNIVERSAL_DATA_FOR_REHYDRATION__"[^>]*>(.*?)</script>`)
)

func (e *Extractor) Accept(u *url.URL) bool {
	return reVideoID.MatchString(u.Path) || strings.HasPrefix(u.Host, "vm.") || strings.HasPrefix(u.Host, "vt.")
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	htmlBytes, err := opts.Client.GetContext(ctx, u.String(), map[string]string{
		"Referer": "https://www.tiktok.com/",
	})
	if err != nil {
		return nil, fmt.Errorf("загрузка страницы TikTok: %w", err)
	}
	fallbackID := ""
	if m := reVideoID.FindStringSubmatch(u.Path); m != nil {
		fallbackID = m[1]
	}
	return ParseHTML(string(htmlBytes), fallbackID, u.String())
}

type universalData struct {
	DefaultScope struct {
		VideoDetail struct {
			ItemInfo struct {
				ItemStruct struct {
					ID     string `json:"id"`
					Desc   string `json:"desc"`
					Author struct {
						UniqueID string `json:"uniqueId"`
						Nickname string `json:"nickname"`
					} `json:"author"`
					Video struct {
						Width        int     `json:"width"`
						Height       int     `json:"height"`
						Duration     float64 `json:"duration"`
						Cover        string  `json:"cover"`
						PlayAddr     string  `json:"playAddr"`
						DownloadAddr string  `json:"downloadAddr"`
					} `json:"video"`
					Stats struct {
						PlayCount int64 `json:"playCount"`
						DiggCount int64 `json:"diggCount"`
					} `json:"stats"`
				} `json:"itemStruct"`
			} `json:"itemInfo"`
		} `json:"webapp.video-detail"`
	} `json:"__DEFAULT_SCOPE__"`
}

// ParseHTML извлекает видео из блока __UNIVERSAL_DATA_FOR_REHYDRATION__ HTML-страницы TikTok.
func ParseHTML(html, fallbackID, pageURL string) (*model.VideoInfo, error) {
	m := reRehydration.FindStringSubmatch(html)
	if m == nil {
		return nil, fmt.Errorf("блок __UNIVERSAL_DATA_FOR_REHYDRATION__ не найден в HTML TikTok")
	}
	var ud universalData
	if err := json.Unmarshal([]byte(m[1]), &ud); err != nil {
		return nil, fmt.Errorf("разбор JSON TikTok: %w", err)
	}
	item := ud.DefaultScope.VideoDetail.ItemInfo.ItemStruct
	id := item.ID
	if id == "" {
		id = fallbackID
	}
	title := strings.TrimSpace(item.Desc)
	if title == "" {
		title = "TikTok " + id
	}
	info := &model.VideoInfo{
		ID:         id,
		Title:      title,
		Uploader:   item.Author.Nickname,
		UploaderID: item.Author.UniqueID,
		Duration:   item.Video.Duration,
		ViewCount:  item.Stats.PlayCount,
		LikeCount:  item.Stats.DiggCount,
		Thumbnail:  item.Video.Cover,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "tiktok",
	}

	hdrs := map[string]string{"Referer": "https://www.tiktok.com/"}
	if item.Video.PlayAddr != "" {
		info.Formats = append(info.Formats, model.Format{
			ID:          "play",
			URL:         item.Video.PlayAddr,
			Ext:         "mp4",
			VCodec:      "h264",
			ACodec:      "aac",
			Protocol:    "https",
			Width:       item.Video.Width,
			Height:      item.Video.Height,
			HasVideo:    true,
			HasAudio:    true,
			Quality:     10000 + item.Video.Height + 100,
			Label:       "no-watermark",
			HTTPHeaders: hdrs,
		})
	}
	if item.Video.DownloadAddr != "" && item.Video.DownloadAddr != item.Video.PlayAddr {
		info.Formats = append(info.Formats, model.Format{
			ID:          "download",
			URL:         item.Video.DownloadAddr,
			Ext:         "mp4",
			VCodec:      "h264",
			ACodec:      "aac",
			Protocol:    "https",
			Width:       item.Video.Width,
			Height:      item.Video.Height,
			HasVideo:    true,
			HasAudio:    true,
			Quality:     10000 + item.Video.Height + 50,
			Label:       "download",
			HTTPHeaders: hdrs,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки TikTok не найдены для %s", id)
	}
	return info, nil
}
