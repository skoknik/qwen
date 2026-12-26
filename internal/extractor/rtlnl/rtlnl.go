// Package rtlnl — экстрактор RTL Nederland rtl.nl (1-to-1 аналог yt_dlp/extractor/rtlnl.py).
package rtlnl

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

func (e *Extractor) Name() string { return "rtlnl" }

func (e *Extractor) Domains() []string {
	return []string{"rtl.nl", "www.rtl.nl", "rtlxl.nl", "www.rtlxl.nl", "rtlnieuws.nl", "www.rtlnieuws.nl"}
}

var reRTLNLID = regexp.MustCompile(`/(?:video|item)/([0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12})`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reRTLNLID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reRTLNLID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь UUID RTL.nl из %s", u)
	}
	uuid := m[1]
	apiURL := "https://www.rtl.nl/system/s4m/vfd/version=2/uuid=" + uuid + "/fmt=adaptive/"
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("RTL.nl API: %w", err)
	}
	return ParseVFDJSON(raw, uuid, u.String())
}

type rtlNLResp struct {
	Meta struct {
		VideoHost string `json:"videohost"`
	} `json:"meta"`
	Material []struct {
		Title     string  `json:"title"`
		Synopsis  string  `json:"synopsis"`
		Duration  float64 `json:"duration"`
		VideoPath string  `json:"videopath"`
	} `json:"material"`
}

// ParseVFDJSON разбирает JSON VFD API RTL Nederland.
func ParseVFDJSON(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	var resp rtlNLResp
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("разбор JSON RTL.nl: %w", err)
	}
	if len(resp.Material) == 0 || resp.Material[0].VideoPath == "" {
		return nil, fmt.Errorf("потоки RTL.nl %s не найдены", id)
	}
	mat := resp.Material[0]
	streamURL := resp.Meta.VideoHost + mat.VideoPath
	return &model.VideoInfo{
		ID:          id,
		Title:       mat.Title,
		Description: mat.Synopsis,
		Duration:    mat.Duration,
		Uploader:    "RTL Nederland",
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "rtlnl",
		Formats: []model.Format{{
			ID:       "hls",
			URL:      streamURL,
			Ext:      "mp4",
			Protocol: "m3u8",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		}},
	}, nil
}
