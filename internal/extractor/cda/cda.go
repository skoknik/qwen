// Package cda — экстрактор CDA.pl (1-to-1 аналог yt_dlp/extractor/cda.py).
package cda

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

func (e *Extractor) Name() string { return "cda" }

func (e *Extractor) Domains() []string {
	return []string{"cda.pl", "www.cda.pl", "ebd.cda.pl"}
}

var reCDAID = regexp.MustCompile(`/(?:video|\d+x\d+)/([0-9a-zA-Z]+)`)
var reCDAData = regexp.MustCompile(`player_data=['"](\{[^'"]+\})['"]`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reCDAID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reCDAID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID CDA.pl из %s", u)
	}
	id := m[1]
	page, err := opts.Client.GetContext(ctx, u.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("загрузка CDA.pl: %w", err)
	}
	dm := reCDAData.FindSubmatch(page)
	if dm == nil {
		return nil, fmt.Errorf("player_data CDA.pl %s не найден", id)
	}
	return ParsePlayerDataJSON(dm[1], id, u.String())
}

type cdaData struct {
	Video struct {
		ID       string  `json:"id"`
		Title    string  `json:"title"`
		Duration float64 `json:"duration"`
		Thumb    string  `json:"thumb"`
		File     string  `json:"file"`
		Quality  string  `json:"quality"`
	} `json:"video"`
}

// ParsePlayerDataJSON разбирает JSON player_data CDA.pl.
func ParsePlayerDataJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var resp cdaData
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("разбор JSON CDA.pl: %w", err)
	}
	v := resp.Video
	id := v.ID
	if id == "" {
		id = fallbackID
	}
	if v.File == "" {
		return nil, fmt.Errorf("поток CDA.pl %s не найден", id)
	}
	fid := v.Quality
	if fid == "" {
		fid = "mp4"
	}
	return &model.VideoInfo{
		ID:         id,
		Title:      v.Title,
		Duration:   v.Duration,
		Thumbnail:  v.Thumb,
		Uploader:   "CDA.pl",
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "cda",
		Formats: []model.Format{{
			ID:       fid,
			URL:      v.File,
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		}},
	}, nil
}
