// Package sonyliv — экстрактор SonyLIV sonyliv.com (1-to-1 аналог yt_dlp/extractor/sonyliv.py).
package sonyliv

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

func (e *Extractor) Name() string { return "sonyliv" }

func (e *Extractor) Domains() []string {
	return []string{"sonyliv.com", "www.sonyliv.com"}
}

var reSonyLIVID = regexp.MustCompile(`-(\d{8,})(?:/|$)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reSonyLIVID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reSonyLIVID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID SonyLIV из %s", u)
	}
	id := m[1]
	apiURL := "https://apiv2.sonyliv.com/AGL/1.4/A/ENG/WEB/ALL/CONTENT/VIDEOURL/VOD/" + id
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("SonyLIV API: %w", err)
	}
	return ParseVideoJSON(raw, id, u.String())
}

type sonyLIVResp struct {
	ResultObj struct {
		Src         string  `json:"src"`
		Title       string  `json:"title"`
		Description string  `json:"shortDesc"`
		Duration    float64 `json:"duration"`
		ShowTitle   string  `json:"showTitle"`
		Thumbnail   string  `json:"thumbnail"`
	} `json:"resultObj"`
}

// ParseVideoJSON разбирает ответ apiv2.sonyliv.com.
func ParseVideoJSON(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	var resp sonyLIVResp
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("разбор JSON SonyLIV: %w", err)
	}
	r := resp.ResultObj
	if r.Src == "" {
		return nil, fmt.Errorf("поток SonyLIV %s не найден", id)
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       r.Title,
		Description: r.Description,
		Series:      r.ShowTitle,
		Duration:    r.Duration,
		Thumbnail:   r.Thumbnail,
		Uploader:    "SonyLIV",
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "sonyliv",
		Formats: []model.Format{{
			ID:       "hls",
			URL:      r.Src,
			Ext:      "mp4",
			Protocol: "m3u8",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		}},
	}, nil
}
