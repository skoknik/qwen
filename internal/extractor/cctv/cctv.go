// Package cctv — экстрактор CCTV tv.cctv.com (1-to-1 аналог yt_dlp/extractor/cctv.py).
package cctv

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

func (e *Extractor) Name() string { return "cctv" }

func (e *Extractor) Domains() []string {
	return []string{"cctv.com", "tv.cctv.com", "news.cctv.com", "english.cctv.com"}
}

var reCCTVID = regexp.MustCompile(`/(VIDE[A-Za-z0-9]+)\.shtml`)
var reCCTVGuid = regexp.MustCompile(`guid\s*=\s*["']([0-9a-f]{32})["']`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reCCTVID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	page, err := opts.Client.GetContext(ctx, u.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("загрузка CCTV: %w", err)
	}
	gm := reCCTVGuid.FindSubmatch(page)
	if gm == nil {
		return nil, fmt.Errorf("guid видео CCTV не найден на %s", u)
	}
	guid := string(gm[1])
	apiURL := "https://vdn.apps.cntv.cn/api/getHttpVideoInfo.do?pid=" + guid
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("CCTV API: %w", err)
	}
	return ParseVideoInfoJSON(raw, guid, u.String())
}

type cctvResp struct {
	Title     string `json:"title"`
	HLSURL    string `json:"hls_url"`
	Manifest  struct {
		HLSURL string `json:"hls_h5e_url"`
	} `json:"manifest"`
	Video struct {
		TotalLength string `json:"totalLength"`
		Chapters    []struct {
			URL string `json:"url"`
		} `json:"chapters"`
	} `json:"video"`
}

// ParseVideoInfoJSON разбирает ответ getHttpVideoInfo.do CCTV.
func ParseVideoInfoJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var resp cctvResp
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("разбор JSON CCTV: %w", err)
	}
	info := &model.VideoInfo{
		ID:         fallbackID,
		Title:      resp.Title,
		Uploader:   "CCTV",
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "cctv",
	}
	hls := resp.HLSURL
	if hls == "" {
		hls = resp.Manifest.HLSURL
	}
	if hls != "" {
		info.Formats = append(info.Formats, model.Format{
			ID:       "hls",
			URL:      hls,
			Ext:      "mp4",
			Protocol: "m3u8",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	for i, ch := range resp.Video.Chapters {
		if ch.URL == "" {
			continue
		}
		info.Formats = append(info.Formats, model.Format{
			ID:       fmt.Sprintf("mp4-%d", i),
			URL:      ch.URL,
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки CCTV %s не найдены", fallbackID)
	}
	return info, nil
}
