// Package weibo — экстрактор Sina Weibo weibo.com / video.weibo.com (1-to-1 аналог yt_dlp/extractor/weibo.py).
package weibo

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

func (e *Extractor) Name() string { return "weibo" }

func (e *Extractor) Domains() []string {
	return []string{"weibo.com", "www.weibo.com", "video.weibo.com", "m.weibo.cn"}
}

var (
	reWeiboStatus = regexp.MustCompile(`/(?:status|detail|\d+)/([A-Za-z0-9]+)`)
	reWeiboFID    = regexp.MustCompile(`\b(\d{4}:[a-zA-Z0-9]+)\b`)
)

func (e *Extractor) Accept(u *url.URL) bool {
	return reWeiboStatus.MatchString(u.Path) || u.Query().Get("fid") != ""
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := u.Query().Get("fid")
	if id == "" {
		if m := reWeiboStatus.FindStringSubmatch(u.Path); m != nil {
			id = m[1]
		}
	}
	if id == "" {
		return nil, fmt.Errorf("не удалось извлечь ID Weibo из %s", u)
	}
	apiURL := "https://weibo.com/ajax/statuses/show?id=" + url.QueryEscape(id)
	raw, err := opts.Client.GetContext(ctx, apiURL, map[string]string{"Referer": "https://weibo.com/"})
	if err != nil {
		return nil, fmt.Errorf("Weibo API: %w", err)
	}
	return ParseStatusJSON(raw, id, u.String())
}

type weiboStatus struct {
	IDStr    string `json:"idstr"`
	TextRaw  string `json:"text_raw"`
	User     struct {
		ScreenName string `json:"screen_name"`
	} `json:"user"`
	PageInfo struct {
		PageTitle string `json:"page_title"`
		PagePic   string `json:"page_pic"`
		MediaInfo struct {
			Duration     float64 `json:"duration"`
			StreamURL    string  `json:"stream_url"`
			StreamURLHD  string  `json:"stream_url_hd"`
			PlaybackList []struct {
				PlayInfo struct {
					URL     string `json:"url"`
					Width   int    `json:"width"`
					Height  int    `json:"height"`
					Bitrate int    `json:"bitrate"`
				} `json:"play_info"`
			} `json:"playback_list"`
		} `json:"media_info"`
	} `json:"page_info"`
}

// ParseStatusJSON разбирает JSON weibo.com/ajax/statuses/show.
func ParseStatusJSON(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	var st weiboStatus
	if err := json.Unmarshal(data, &st); err != nil {
		return nil, fmt.Errorf("разбор JSON Weibo: %w", err)
	}
	if st.IDStr != "" {
		id = st.IDStr
	}
	title := st.PageInfo.PageTitle
	if title == "" {
		title = st.TextRaw
	}
	mi := st.PageInfo.MediaInfo
	info := &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: st.TextRaw,
		Uploader:    st.User.ScreenName,
		Duration:    mi.Duration,
		Thumbnail:   st.PageInfo.PagePic,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "weibo",
	}
	for i, pb := range mi.PlaybackList {
		pi := pb.PlayInfo
		if pi.URL == "" {
			continue
		}
		proto := "https"
		if strings.Contains(pi.URL, ".m3u8") {
			proto = "m3u8"
		}
		info.Formats = append(info.Formats, model.Format{
			ID:       fmt.Sprintf("weibo-%d", i),
			URL:      pi.URL,
			Ext:      "mp4",
			Protocol: proto,
			Width:    pi.Width,
			Height:   pi.Height,
			TBR:      float64(pi.Bitrate) / 1000.0,
			HasVideo: true,
			HasAudio: true,
			Quality:  10000 + pi.Height,
		})
	}
	if len(info.Formats) == 0 && mi.StreamURLHD != "" {
		info.Formats = append(info.Formats, model.Format{
			ID:       "weibo-hd",
			URL:      mi.StreamURLHD,
			Ext:      "mp4",
			Protocol: "https",
			Height:   720,
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		})
	}
	if len(info.Formats) == 0 && mi.StreamURL != "" {
		info.Formats = append(info.Formats, model.Format{
			ID:       "weibo-sd",
			URL:      mi.StreamURL,
			Ext:      "mp4",
			Protocol: "https",
			Height:   480,
			HasVideo: true,
			HasAudio: true,
			Quality:  10480,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки Weibo %s не найдены", id)
	}
	return info, nil
}
