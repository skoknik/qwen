// Package amcnetworks — экстрактор AMC Networks (AMC, IFC, BBC America, WE tv) (1-to-1 аналог yt_dlp/extractor/amcnetworks.py).
package amcnetworks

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

func (e *Extractor) Name() string { return "amcnetworks" }

func (e *Extractor) Domains() []string {
	return []string{
		"amc.com", "www.amc.com",
		"ifc.com", "www.ifc.com",
		"bbcamerica.com", "www.bbcamerica.com",
		"wetv.com", "www.wetv.com",
		"sundancetv.com", "www.sundancetv.com",
	}
}

var reAMCID = regexp.MustCompile(`/(?:videos|shows/[^/?#]+/video-extras)/([^/?#]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reAMCID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reAMCID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID AMC Networks из %s", u)
	}
	slug := m[1]
	apiURL := "https://content-delivery-gw.svc.ds.amcn.com/api/v2/content/amcn/amc/url" + u.Path
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("AMC Networks API: %w", err)
	}
	return ParseContentJSON(raw, slug, u.String())
}

type amcResp struct {
	Data struct {
		ID          string  `json:"id"`
		Title       string  `json:"title"`
		Description string  `json:"description"`
		Duration    float64 `json:"duration"`
		StreamURL   string  `json:"streamUrl"`
	} `json:"data"`
}

// ParseContentJSON разбирает JSON видео AMC Networks.
func ParseContentJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var resp amcResp
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("разбор JSON AMC Networks: %w", err)
	}
	d := resp.Data
	id := d.ID
	if id == "" {
		id = fallbackID
	}
	if d.StreamURL == "" {
		return nil, fmt.Errorf("поток AMC Networks %s не найден", id)
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       d.Title,
		Description: d.Description,
		Duration:    d.Duration,
		Uploader:    "AMC Networks",
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "amcnetworks",
		Formats: []model.Format{{
			ID:       "hls",
			URL:      d.StreamURL,
			Ext:      "mp4",
			Protocol: "m3u8",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		}},
	}, nil
}
