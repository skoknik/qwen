// Package canalplus — экстрактор Canal+ / myCANAL canalplus.com (1-to-1 аналог yt_dlp/extractor/canalplus.py).
package canalplus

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

func (e *Extractor) Name() string { return "canalplus" }

func (e *Extractor) Domains() []string {
	return []string{"canalplus.com", "www.canalplus.com", "cnews.fr", "www.cnews.fr"}
}

var reCanalPlusID = regexp.MustCompile(`/p/(\d+)|/h/(\d+_\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reCanalPlusID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reCanalPlusID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID Canal+ из %s", u)
	}
	id := m[1]
	if id == "" {
		id = m[2]
	}
	apiURL := "https://secure-service.canal-plus.com/video/rest/getVideosLiees/cplus/" + id + "?format=json"
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("Canal+ API: %w", err)
	}
	return ParseVideoJSON(raw, id, u.String())
}

type canalPlusVideo struct {
	ID    string `json:"ID"`
	Infos struct {
		Titrage struct {
			Titre     string `json:"TITRE"`
			SousTitre string `json:"SOUS_TITRE"`
		} `json:"TITRAGE"`
		Description string `json:"DESCRIPTION"`
	} `json:"INFOS"`
	Media struct {
		Images struct {
			Grand string `json:"GRAND"`
		} `json:"IMAGES"`
		Videos map[string]string `json:"VIDEOS"`
	} `json:"MEDIA"`
}

// ParseVideoJSON разбирает JSON getVideosLiees Canal+.
func ParseVideoJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var v canalPlusVideo
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, fmt.Errorf("разбор JSON Canal+: %w", err)
	}
	id := v.ID
	if id == "" {
		id = fallbackID
	}
	title := v.Infos.Titrage.Titre
	if v.Infos.Titrage.SousTitre != "" {
		title += " - " + v.Infos.Titrage.SousTitre
	}
	info := &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: v.Infos.Description,
		Thumbnail:   v.Media.Images.Grand,
		Uploader:    "Canal+",
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "canalplus",
	}
	for k, streamURL := range v.Media.Videos {
		if streamURL == "" {
			continue
		}
		proto := "https"
		if k == "HLS" || k == "HLS_H264" {
			proto = "m3u8"
		}
		info.Formats = append(info.Formats, model.Format{
			ID:       k,
			URL:      streamURL,
			Ext:      "mp4",
			Protocol: proto,
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки Canal+ %s не найдены", id)
	}
	return info, nil
}
