// Package daum — экстрактор Daum TV / Media media.daum.net (1-to-1 аналог yt_dlp/extractor/daum.py).
package daum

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

func (e *Extractor) Name() string { return "daum" }

func (e *Extractor) Domains() []string {
	return []string{"tvpot.daum.net", "media.daum.net", "v.daum.net"}
}

var reDaumID = regexp.MustCompile(`/(?:v|clip)/([A-Za-z0-9_-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reDaumID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reDaumID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID Daum из %s", u)
	}
	id := m[1]
	apiURL := "https://videofarm.daum.net/controller/api/closed/v1_2/IntegratedMovieData.json?vid=" + url.QueryEscape(id)
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("Daum API: %w", err)
	}
	return ParseMovieJSON(raw, id, u.String())
}

type daumResp struct {
	Title      string  `json:"title"`
	Duration   float64 `json:"duration"`
	Thumbnail  string  `json:"thumbnail"`
	OutputList []struct {
		Profile string `json:"profile"`
		URL     string `json:"url"`
		Height  int    `json:"height"`
	} `json:"output_list"`
}

// ParseMovieJSON разбирает JSON видео Daum VideoFarm.
func ParseMovieJSON(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	var resp daumResp
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("разбор JSON Daum: %w", err)
	}
	info := &model.VideoInfo{
		ID:         id,
		Title:      resp.Title,
		Duration:   resp.Duration,
		Thumbnail:  resp.Thumbnail,
		Uploader:   "Daum",
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "daum",
	}
	for i, o := range resp.OutputList {
		if o.URL == "" {
			continue
		}
		fid := o.Profile
		if fid == "" {
			fid = fmt.Sprintf("mp4-%d", i)
		}
		info.Formats = append(info.Formats, model.Format{
			ID:       fid,
			URL:      o.URL,
			Ext:      "mp4",
			Protocol: "https",
			Height:   o.Height,
			HasVideo: true,
			HasAudio: true,
			Quality:  10000 + o.Height,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки Daum %s не найдены", id)
	}
	return info, nil
}
