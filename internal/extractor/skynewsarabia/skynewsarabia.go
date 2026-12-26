// Package skynewsarabia — экстрактор Sky News Arabia (1-to-1 аналог yt_dlp/extractor/skynewsarabia.py).
package skynewsarabia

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

func (e *Extractor) Name() string { return "skynewsarabia" }

func (e *Extractor) Domains() []string {
	return []string{"skynewsarabia.com", "www.skynewsarabia.com"}
}

var reSNAID = regexp.MustCompile(`/(?:video|program|web/video)/(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reSNAID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reSNAID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID Sky News Arabia из %s", u)
	}
	id := m[1]
	apiURL := "https://api.skynewsarabia.com/rest/v2/video/" + id + ".json"
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("Sky News Arabia API: %w", err)
	}
	return ParseVideoJSON(raw, id, u.String())
}

type snaResp struct {
	ID         string  `json:"id"`
	Headline   string  `json:"headline"`
	Summary    string  `json:"summary"`
	Duration   float64 `json:"duration"`
	MediaAsset struct {
		HLSURL string `json:"hlsUrl"`
		MP4URL string `json:"mp4Url"`
		Image  string `json:"imageUrl"`
	} `json:"mediaAsset"`
}

// ParseVideoJSON разбирает JSON видео Sky News Arabia.
func ParseVideoJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var resp snaResp
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("разбор JSON Sky News Arabia: %w", err)
	}
	id := resp.ID
	if id == "" {
		id = fallbackID
	}
	info := &model.VideoInfo{
		ID:          id,
		Title:       resp.Headline,
		Description: resp.Summary,
		Duration:    resp.Duration,
		Thumbnail:   resp.MediaAsset.Image,
		Uploader:    "Sky News Arabia",
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "skynewsarabia",
	}
	if resp.MediaAsset.HLSURL != "" {
		info.Formats = append(info.Formats, model.Format{
			ID:       "hls",
			URL:      resp.MediaAsset.HLSURL,
			Ext:      "mp4",
			Protocol: "m3u8",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	if resp.MediaAsset.MP4URL != "" {
		info.Formats = append(info.Formats, model.Format{
			ID:       "mp4",
			URL:      resp.MediaAsset.MP4URL,
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки Sky News Arabia %s не найдены", id)
	}
	return info, nil
}
