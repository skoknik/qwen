// Package cbc — экстрактор CBC / CBC Gem cbc.ca / gem.cbc.ca (1-to-1 аналог yt_dlp/extractor/cbc.py).
package cbc

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"regexp"
	"strings"

	"github.com/godl/godl/internal/extractor"
	"github.com/godl/godl/internal/model"
)

func init() { extractor.Register(&Extractor{}) }

type Extractor struct{}

func (e *Extractor) Name() string { return "cbc" }

func (e *Extractor) Domains() []string {
	return []string{"cbc.ca", "www.cbc.ca", "gem.cbc.ca"}
}

var reCBCID = regexp.MustCompile(`/(?:player/play/(?:video/)?|media/)([0-9.]+|[a-zA-Z0-9_-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reCBCID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reCBCID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID CBC из %s", u)
	}
	id := m[1]
	apiURL := "https://services.radio-canada.ca/media/validation/v2/?appCode=medianet&connectionType=hd&deviceType=ipad&idMedia=" + url.QueryEscape(id) + "&output=json"
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("CBC media validation: %w", err)
	}
	return ParseValidationJSON(raw, id, u.String())
}

type cbcValidation struct {
	URL   string `json:"url"`
	Title string `json:"title"`
	Params []struct {
		Name  string `json:"name"`
		Value string `json:"value"`
	} `json:"params"`
}

// ParseValidationJSON разбирает JSON CBC / Radio-Canada validation v2.
func ParseValidationJSON(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	var v cbcValidation
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, fmt.Errorf("разбор JSON CBC: %w", err)
	}
	if v.URL == "" {
		return nil, fmt.Errorf("поток CBC %s не найден", id)
	}
	proto := "https"
	if strings.Contains(v.URL, ".m3u8") {
		proto = "m3u8"
	} else if strings.Contains(v.URL, ".mpd") {
		proto = "dash"
	}
	title := v.Title
	if title == "" {
		title = "CBC " + id
	}
	return &model.VideoInfo{
		ID:         id,
		Title:      title,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "cbc",
		Formats: []model.Format{{
			ID:       "cbc-" + proto,
			URL:      v.URL,
			Ext:      "mp4",
			Protocol: proto,
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		}},
	}, nil
}
