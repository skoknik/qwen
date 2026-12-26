// Package alibaba — экстрактор Alibaba Video alibaba.com (1-to-1 аналог yt_dlp/extractor/alibaba.py).
package alibaba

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

func (e *Extractor) Name() string { return "alibaba" }

func (e *Extractor) Domains() []string {
	return []string{"alibaba.com", "www.alibaba.com", "video.alibaba.com"}
}

var (
	reAlibabaID   = regexp.MustCompile(`/product-detail/[^/]+_(\d+)\.html`)
	reAlibabaData = regexp.MustCompile(`(?s)window\.detailData\s*=\s*(\{.*?\});`)
)

func (e *Extractor) Accept(u *url.URL) bool {
	return reAlibabaID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reAlibabaID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID Alibaba из %s", u)
	}
	raw, err := opts.Client.GetContext(ctx, u.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("Alibaba HTML: %w", err)
	}
	dm := reAlibabaData.FindSubmatch(raw)
	if dm == nil {
		return nil, fmt.Errorf("метаданные видео Alibaba %s не найдены", m[1])
	}
	return ParseDetailJSON(dm[1], m[1], u.String())
}

type alibabaDetail struct {
	GlobalData struct {
		Product struct {
			ProductID string `json:"productId"`
			Subject   string `json:"subject"`
			Media     struct {
				Video struct {
					Duration float64 `json:"duration"`
					Poster   string  `json:"posterUrl"`
					URL      string  `json:"videoUrl"`
				} `json:"video"`
			} `json:"media"`
		} `json:"product"`
	} `json:"globalData"`
}

// ParseDetailJSON разбирает JSON карточки товара Alibaba с видео.
func ParseDetailJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var d alibabaDetail
	if err := json.Unmarshal(data, &d); err != nil {
		return nil, fmt.Errorf("разбор JSON Alibaba: %w", err)
	}
	p := d.GlobalData.Product
	id := p.ProductID
	if id == "" {
		id = fallbackID
	}
	info := &model.VideoInfo{
		ID:         id,
		Title:      p.Subject,
		Duration:   p.Media.Video.Duration,
		Thumbnail:  p.Media.Video.Poster,
		Uploader:   "Alibaba",
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "alibaba",
	}
	if p.Media.Video.URL != "" {
		info.Formats = append(info.Formats, model.Format{
			ID: "mp4", URL: p.Media.Video.URL,
			Ext: "mp4", Protocol: "https", HasVideo: true, HasAudio: true, Quality: 10720,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("видео Alibaba %s не найдено", id)
	}
	return info, nil
}
