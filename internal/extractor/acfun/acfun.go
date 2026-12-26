// Package acfun — экстрактор AcFun acfun.cn (1-to-1 аналог yt_dlp/extractor/acfun.py).
package acfun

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

func (e *Extractor) Name() string { return "acfun" }

func (e *Extractor) Domains() []string {
	return []string{"acfun.cn", "www.acfun.cn", "m.acfun.cn"}
}

var reAcFunID = regexp.MustCompile(`/v/ac(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reAcFunID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reAcFunID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID AcFun из %s", u)
	}
	id := m[1]
	htmlDoc, err := extractor.DownloadWebpage(ctx, u.String(), opts, nil)
	if err != nil {
		return nil, fmt.Errorf("AcFun webpage: %w", err)
	}
	return ParseWebpage(htmlDoc, id, u.String())
}

var reAcFunVideoInfo = regexp.MustCompile(`window\.videoInfo\s*=\s*(\{.*?\});`)

type acfunVideoInfo struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	CoverURL    string `json:"coverUrl"`
	DurationMs  int    `json:"durationMillis"`
	User        struct {
		Name string `json:"name"`
	} `json:"user"`
	CurrentVideoInfo struct {
		KSPlayJSON string `json:"ksPlayJson"`
	} `json:"currentVideoInfo"`
}

type acfunKSPlay struct {
	AdaptationSet []struct {
		Representation []struct {
			URL     string `json:"url"`
			Width   int    `json:"width"`
			Height  int    `json:"height"`
			Bitrate int    `json:"avgBitrate"`
			Quality string `json:"qualityLabel"`
		} `json:"representation"`
	} `json:"adaptationSet"`
}

// ParseWebpage разбирает window.videoInfo и ksPlayJson со страницы AcFun.
func ParseWebpage(htmlDoc, id, pageURL string) (*model.VideoInfo, error) {
	m := reAcFunVideoInfo.FindStringSubmatch(htmlDoc)
	if m == nil {
		return nil, fmt.Errorf("window.videoInfo AcFun %s не найден", id)
	}
	var vi acfunVideoInfo
	if err := json.Unmarshal([]byte(m[1]), &vi); err != nil {
		return nil, fmt.Errorf("разбор JSON AcFun: %w", err)
	}
	info := &model.VideoInfo{
		ID:          id,
		Title:       vi.Title,
		Description: vi.Description,
		Uploader:    vi.User.Name,
		Duration:    float64(vi.DurationMs) / 1000,
		Thumbnail:   vi.CoverURL,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "acfun",
	}
	if vi.CurrentVideoInfo.KSPlayJSON != "" {
		var ks acfunKSPlay
		if err := json.Unmarshal([]byte(vi.CurrentVideoInfo.KSPlayJSON), &ks); err == nil {
			for _, as := range ks.AdaptationSet {
				for i, r := range as.Representation {
					if r.URL == "" {
						continue
					}
					info.Formats = append(info.Formats, model.Format{
						ID:       fmt.Sprintf("acfun-%d", i),
						URL:      r.URL,
						Ext:      "mp4",
						Protocol: "m3u8",
						Width:    r.Width,
						Height:   r.Height,
						TBR:      float64(r.Bitrate) / 1000.0,
						HasVideo: true,
						HasAudio: true,
						Quality:  10000 + r.Height,
					})
				}
			}
		}
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки AcFun %s не найдены", id)
	}
	return info, nil
}
