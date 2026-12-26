// Package ted — экстрактор TED Talks (1-to-1 аналог yt_dlp/extractor/ted.py).
package ted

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

func (e *Extractor) Name() string { return "ted" }

func (e *Extractor) Domains() []string {
	return []string{"ted.com", "embed.ted.com"}
}

var (
	reTalkSlug = regexp.MustCompile(`^/talks/([A-Za-z0-9_]+)`)
	reNextData = regexp.MustCompile(`<script[^>]+id="__NEXT_DATA__"[^>]*>(.*?)</script>`)
)

func (e *Extractor) Accept(u *url.URL) bool {
	return reTalkSlug.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	body, err := extractor.DownloadWebpage(ctx, u.String(), opts, nil)
	if err != nil {
		return nil, fmt.Errorf("загрузка страницы TED: %w", err)
	}
	slug := ""
	if m := reTalkSlug.FindStringSubmatch(u.Path); m != nil {
		slug = m[1]
	}
	return ParseHTML(body, slug, u.String())
}

type tedNextData struct {
	Props struct {
		PageProps struct {
			VideoData struct {
				ID           string  `json:"id"`
				Title        string  `json:"title"`
				Presenter    string  `json:"presenterDisplayName"`
				Duration     float64 `json:"duration"`
				PlayerData   string  `json:"playerData"`
				PrimaryImage string  `json:"primaryImageSet"`
			} `json:"videoData"`
		} `json:"pageProps"`
	} `json:"props"`
}

type tedPlayerData struct {
	Resources struct {
		H264 []struct {
			Bitrate int    `json:"bitrate"`
			File    string `json:"file"`
		} `json:"h264"`
		HLS struct {
			Stream string `json:"stream"`
		} `json:"hls"`
	} `json:"resources"`
}

// ParseHTML извлекает видеопотоки TED Talk из блока __NEXT_DATA__.
func ParseHTML(body, fallbackSlug, pageURL string) (*model.VideoInfo, error) {
	m := reNextData.FindStringSubmatch(body)
	if m == nil {
		return nil, fmt.Errorf("__NEXT_DATA__ не найден на странице TED")
	}
	var nd tedNextData
	if err := json.Unmarshal([]byte(m[1]), &nd); err != nil {
		return nil, fmt.Errorf("разбор __NEXT_DATA__ TED: %w", err)
	}
	vd := nd.Props.PageProps.VideoData
	id := vd.ID
	if id == "" {
		id = fallbackSlug
	}
	title := strings.TrimSpace(vd.Title)
	if title == "" {
		title = extractor.OGSearchTitle(body)
	}
	info := &model.VideoInfo{
		ID:         id,
		Title:      title,
		Uploader:   vd.Presenter,
		Duration:   vd.Duration,
		Thumbnail:  extractor.OGSearchThumbnail(body),
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "ted",
	}

	var pd tedPlayerData
	if vd.PlayerData != "" {
		_ = json.Unmarshal([]byte(vd.PlayerData), &pd)
	}
	for _, h := range pd.Resources.H264 {
		if h.File == "" {
			continue
		}
		info.Formats = append(info.Formats, model.Format{
			ID:       fmt.Sprintf("h264-%dk", h.Bitrate),
			URL:      h.File,
			Ext:      "mp4",
			VCodec:   "h264",
			ACodec:   "aac",
			Protocol: "https",
			TBR:      float64(h.Bitrate),
			HasVideo: true,
			HasAudio: true,
			Quality:  10000 + h.Bitrate,
			Label:    fmt.Sprintf("h264 %dk", h.Bitrate),
		})
	}
	if pd.Resources.HLS.Stream != "" {
		info.Formats = append(info.Formats, model.Format{
			ID:          "hls",
			URL:         pd.Resources.HLS.Stream,
			ManifestURL: pd.Resources.HLS.Stream,
			Ext:         "mp4",
			Protocol:    "m3u8",
			HasVideo:    true,
			HasAudio:    true,
			Quality:     10800,
			Label:       "HLS",
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("форматы TED Talk %s не найдены", id)
	}
	return info, nil
}
