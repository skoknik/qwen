// Package qingting — экстрактор Qingting FM (Китай) qingting.fm / qtfm.cn (1-to-1 аналог yt_dlp/extractor/qingting.py).
package qingting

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

func (e *Extractor) Name() string { return "qingting" }

func (e *Extractor) Domains() []string {
	return []string{"qingting.fm", "www.qingting.fm", "m.qtfm.cn", "qtfm.cn"}
}

var reQingtingID = regexp.MustCompile(`/channels/(\d+)/programs/(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reQingtingID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reQingtingID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID Qingting FM из %s", u)
	}
	apiURL := "https://i.qingting.fm/capi/channel/" + m[1] + "/programs/" + m[2]
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("Qingting FM API: %w", err)
	}
	return ParseProgramJSON(raw, m[2], u.String())
}

type qingtingResp struct {
	Data struct {
		ID       int     `json:"id"`
		Title    string  `json:"title"`
		Duration float64 `json:"duration"`
		Cover    string  `json:"cover"`
		AudioURL string  `json:"audio_url"`
	} `json:"data"`
}

// ParseProgramJSON разбирает JSON выпуска Qingting FM.
func ParseProgramJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var resp qingtingResp
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("разбор JSON Qingting FM: %w", err)
	}
	d := resp.Data
	id := fallbackID
	if d.ID > 0 {
		id = fmt.Sprintf("%d", d.ID)
	}
	info := &model.VideoInfo{
		ID:         id,
		Title:      d.Title,
		Duration:   d.Duration,
		Thumbnail:  d.Cover,
		Uploader:   "Qingting FM",
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "qingting",
	}
	if d.AudioURL != "" {
		info.Formats = append(info.Formats, model.Format{
			ID: "m4a", URL: d.AudioURL,
			Ext: "m4a", Protocol: "https", HasVideo: false, HasAudio: true, Quality: 192,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("аудио Qingting FM %s не найдено", id)
	}
	return info, nil
}
