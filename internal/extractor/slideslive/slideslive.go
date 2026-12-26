// Package slideslive — экстрактор SlidesLive slideslive.com (1-to-1 аналог yt_dlp/extractor/slideslive.py).
package slideslive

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

func (e *Extractor) Name() string { return "slideslive" }

func (e *Extractor) Domains() []string {
	return []string{"slideslive.com", "www.slideslive.com"}
}

var reSlidesLiveID = regexp.MustCompile(`/(\d{6,})`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reSlidesLiveID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reSlidesLiveID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID SlidesLive из %s", u)
	}
	id := m[1]
	apiURL := "https://ben.slideslive.com/player/" + id
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("SlidesLive API: %w", err)
	}
	return ParsePlayerJSON(raw, id, u.String())
}

type slidesLivePlayer struct {
	Title        string `json:"title"`
	Description  string `json:"description"`
	Thumbnail    string `json:"thumbnail"`
	VideoService string `json:"video_service_name"`
	VideoID      string `json:"video_service_id"`
	HLSURL       string `json:"hls_url"`
	Speakers     []struct {
		Name string `json:"name"`
	} `json:"speakers"`
}

// ParsePlayerJSON разбирает JSON ben.slideslive.com/player/<id>.
func ParsePlayerJSON(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	var p slidesLivePlayer
	if err := json.Unmarshal(data, &p); err != nil {
		return nil, fmt.Errorf("разбор JSON SlidesLive: %w", err)
	}
	var speakers []string
	for _, sp := range p.Speakers {
		if sp.Name != "" {
			speakers = append(speakers, sp.Name)
		}
	}
	info := &model.VideoInfo{
		ID:          id,
		Title:       p.Title,
		Description: p.Description,
		Uploader:    strings.Join(speakers, ", "),
		Thumbnail:   p.Thumbnail,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "slideslive",
	}
	if p.HLSURL != "" {
		info.Formats = append(info.Formats, model.Format{
			ID:       "slideslive-hls",
			URL:      p.HLSURL,
			Ext:      "mp4",
			Protocol: "m3u8",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	} else if strings.EqualFold(p.VideoService, "yoda") && p.VideoID != "" {
		info.Formats = append(info.Formats, model.Format{
			ID:       "slideslive-yoda",
			URL:      "https://cdn.slideslive.com/video/" + p.VideoID + "/master.m3u8",
			Ext:      "mp4",
			Protocol: "m3u8",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки SlidesLive %s не найдены", id)
	}
	return info, nil
}
