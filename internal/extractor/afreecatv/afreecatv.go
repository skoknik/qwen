// Package afreecatv — экстрактор SOOP / AfreecaTV (1-to-1 аналог yt_dlp/extractor/afreecatv.py).
package afreecatv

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

func (e *Extractor) Name() string { return "afreecatv" }

func (e *Extractor) Domains() []string {
	return []string{"afreecatv.com", "vod.afreecatv.com", "sooplive.co.kr", "vod.sooplive.co.kr"}
}

var reAfreecaVOD = regexp.MustCompile(`/player/(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reAfreecaVOD.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reAfreecaVOD.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь VOD ID SOOP/AfreecaTV из %s", u)
	}
	id := m[1]
	apiURL := "https://api.m.sooplive.co.kr/station/video/a/view?nTitleNo=" + id + "&nApiLevel=10"
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("SOOP/AfreecaTV API: %w", err)
	}
	return ParseVODJSON(raw, id, u.String())
}

type afreecaResp struct {
	Data struct {
		Title          string `json:"title"`
		BJNick         string `json:"bj_nick"`
		Thumb          string `json:"thumb"`
		TotalFileDur   int    `json:"total_file_duration"`
		Files          []struct {
			File     string `json:"file"`
			Duration int    `json:"duration"`
		} `json:"files"`
	} `json:"data"`
}

// ParseVODJSON разбирает ответ api.m.sooplive.co.kr/station/video/a/view.
func ParseVODJSON(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	var r afreecaResp
	if err := json.Unmarshal(data, &r); err != nil {
		return nil, fmt.Errorf("разбор JSON SOOP/AfreecaTV: %w", err)
	}
	info := &model.VideoInfo{
		ID:         id,
		Title:      r.Data.Title,
		Uploader:   r.Data.BJNick,
		Thumbnail:  r.Data.Thumb,
		Duration:   float64(r.Data.TotalFileDur) / 1000,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "afreecatv",
	}
	for i, f := range r.Data.Files {
		if f.File == "" {
			continue
		}
		info.Formats = append(info.Formats, model.Format{
			ID:       fmt.Sprintf("soop-%d", i),
			URL:      f.File,
			Ext:      "mp4",
			Protocol: "m3u8",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки SOOP/AfreecaTV %s не найдены", id)
	}
	return info, nil
}
