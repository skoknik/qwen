// Package tbs — экстрактор TBS / TNT / TruTV (1-to-1 аналог yt_dlp/extractor/tbs.py).
package tbs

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

func (e *Extractor) Name() string { return "tbs" }

func (e *Extractor) Domains() []string {
	return []string{"tbs.com", "www.tbs.com", "tntdrama.com", "www.tntdrama.com", "trutv.com", "www.trutv.com"}
}

var reTBSPath = regexp.MustCompile(`/(?:videos|shows|movies)/[^?#]+`)
var reTBSState = regexp.MustCompile(`<script[^>]+id=["']__NEXT_DATA__["'][^>]*>(.*?)</script>`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reTBSPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	page, err := opts.Client.GetContext(ctx, u.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("загрузка TBS: %w", err)
	}
	m := reTBSState.FindSubmatch(page)
	if m == nil {
		return nil, fmt.Errorf("данные TBS не найдены на %s", u)
	}
	return ParseStateJSON(m[1], u.String())
}

type tbsState struct {
	Props struct {
		PageProps struct {
			Video struct {
				ID          string  `json:"mediaId"`
				Title       string  `json:"title"`
				Description string  `json:"description"`
				Duration    float64 `json:"duration"`
				Series      string  `json:"seriesName"`
				Thumbnail   string  `json:"thumbnail"`
				StreamURL   string  `json:"streamUrl"`
			} `json:"video"`
		} `json:"pageProps"`
	} `json:"props"`
}

// ParseStateJSON разбирает __NEXT_DATA__ JSON страницы TBS/TNT/TruTV.
func ParseStateJSON(data []byte, pageURL string) (*model.VideoInfo, error) {
	var st tbsState
	if err := json.Unmarshal(data, &st); err != nil {
		return nil, fmt.Errorf("разбор JSON TBS: %w", err)
	}
	v := st.Props.PageProps.Video
	if v.StreamURL == "" {
		return nil, fmt.Errorf("поток TBS не найден")
	}
	return &model.VideoInfo{
		ID:          v.ID,
		Title:       v.Title,
		Description: v.Description,
		Duration:    v.Duration,
		Series:      v.Series,
		Thumbnail:   v.Thumbnail,
		Uploader:    "TBS",
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "tbs",
		Formats: []model.Format{{
			ID:       "hls",
			URL:      v.StreamURL,
			Ext:      "mp4",
			Protocol: "m3u8",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		}},
	}, nil
}
