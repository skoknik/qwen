// Package rds — экстрактор RDS Canada rds.ca (1-to-1 аналог yt_dlp/extractor/rds.py).
package rds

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

func (e *Extractor) Name() string { return "rds" }

func (e *Extractor) Domains() []string {
	return []string{"rds.ca", "www.rds.ca"}
}

var reRDSID = regexp.MustCompile(`/videos/[^/?#]+-(\d+\.\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reRDSID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reRDSID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID RDS из %s", u)
	}
	id := m[1]
	apiURL := "https://capi.9c9media.com/destinations/rds_web/platforms/desktop/contents/" + id
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("RDS API: %w", err)
	}
	return ParseContentJSON(raw, id, u.String())
}

type rdsResp struct {
	ID       int64   `json:"Id"`
	Name     string  `json:"Name"`
	Desc     string  `json:"Desc"`
	Duration float64 `json:"Duration"`
	HLSURL   string  `json:"HlsUrl"`
}

// ParseContentJSON разбирает JSON контента RDS Canada.
func ParseContentJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var resp rdsResp
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("разбор JSON RDS: %w", err)
	}
	id := fallbackID
	if resp.ID > 0 {
		id = fmt.Sprintf("%d", resp.ID)
	}
	if resp.HLSURL == "" {
		return nil, fmt.Errorf("поток RDS %s не найден", id)
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       resp.Name,
		Description: resp.Desc,
		Duration:    resp.Duration,
		Uploader:    "RDS",
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "rds",
		Formats: []model.Format{{
			ID:       "hls",
			URL:      resp.HLSURL,
			Ext:      "mp4",
			Protocol: "m3u8",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		}},
	}, nil
}
