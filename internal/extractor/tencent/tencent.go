// Package tencent — экстрактор Tencent Video v.qq.com (1-to-1 аналог yt_dlp/extractor/tencent.py).
package tencent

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

func (e *Extractor) Name() string { return "tencent" }

func (e *Extractor) Domains() []string {
	return []string{"v.qq.com", "qq.com", "wetv.vip"}
}

var reTencentID = regexp.MustCompile(`/(?:x/cover/[^/]+/|x/page/|play/)([a-zA-Z0-9]+)\.html`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reTencentID.MatchString(u.Path) || u.Query().Get("vid") != ""
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := u.Query().Get("vid")
	if id == "" {
		if m := reTencentID.FindStringSubmatch(u.Path); m != nil {
			id = m[1]
		}
	}
	if id == "" {
		return nil, fmt.Errorf("не удалось извлечь ID Tencent Video из %s", u)
	}
	apiURL := "https://vv.video.qq.com/getinfo?vids=" + url.QueryEscape(id) + "&platform=101001&otype=json"
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("Tencent Video API: %w", err)
	}
	return ParseGetInfoJSON(raw, id, u.String())
}

type tencentResp struct {
	VL struct {
		VI []struct {
			VID string  `json:"vid"`
			TI  string  `json:"ti"`
			TD  float64 `json:"td,string"`
			UL  struct {
				UI []struct {
					URL string `json:"url"`
				} `json:"ui"`
			} `json:"ul"`
			FN string `json:"fn"`
		} `json:"vi"`
	} `json:"vl"`
}

// ParseGetInfoJSON разбирает JSON vv.video.qq.com/getinfo.
func ParseGetInfoJSON(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	var r tencentResp
	if err := json.Unmarshal(data, &r); err != nil {
		return nil, fmt.Errorf("разбор JSON Tencent Video: %w", err)
	}
	if len(r.VL.VI) == 0 {
		return nil, fmt.Errorf("видео Tencent %s не найдено", id)
	}
	vi := r.VL.VI[0]
	if vi.VID != "" {
		id = vi.VID
	}
	info := &model.VideoInfo{
		ID:         id,
		Title:      vi.TI,
		Duration:   vi.TD,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "tencent",
	}
	for i, ui := range vi.UL.UI {
		if ui.URL == "" {
			continue
		}
		streamURL := ui.URL
		if vi.FN != "" {
			streamURL += vi.FN
		}
		info.Formats = append(info.Formats, model.Format{
			ID:       fmt.Sprintf("qq-%d", i),
			URL:      streamURL,
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки Tencent %s не найдены", id)
	}
	return info, nil
}
