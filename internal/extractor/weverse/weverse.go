// Package weverse — экстрактор Weverse weverse.io (1-to-1 аналог yt_dlp/extractor/weverse.py).
package weverse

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

func (e *Extractor) Name() string { return "weverse" }

func (e *Extractor) Domains() []string {
	return []string{"weverse.io", "www.weverse.io"}
}

var reWeverseID = regexp.MustCompile(`/[^/]+/(?:live|media|moment)/([0-9-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reWeverseID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reWeverseID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID Weverse из %s", u)
	}
	id := m[1]
	apiURL := "https://global.apis.naver.com/weverse/wevweb/post/v1.0/post-" + id
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("Weverse API: %w", err)
	}
	return ParsePostJSON(raw, id, u.String())
}

type weversePost struct {
	PostID    string `json:"postId"`
	Title     string `json:"title"`
	Body      string `json:"body"`
	Author    struct {
		ProfileName string `json:"profileName"`
	} `json:"author"`
	Extension struct {
		Video struct {
			PlayTime int    `json:"playTime"`
			Thumb    string `json:"thumb"`
			PlayInfo struct {
				HLSURL string `json:"hlsUrl"`
				Videos []struct {
					URL    string `json:"source"`
					Width  int    `json:"width"`
					Height int    `json:"height"`
				} `json:"videos"`
			} `json:"playInfo"`
		} `json:"video"`
	} `json:"extension"`
}

// ParsePostJSON разбирает JSON-пост Weverse API.
func ParsePostJSON(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	var p weversePost
	if err := json.Unmarshal(data, &p); err != nil {
		return nil, fmt.Errorf("разбор JSON Weverse: %w", err)
	}
	v := p.Extension.Video
	info := &model.VideoInfo{
		ID:          id,
		Title:       p.Title,
		Description: p.Body,
		Uploader:    p.Author.ProfileName,
		Duration:    float64(v.PlayTime),
		Thumbnail:   v.Thumb,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "weverse",
	}
	if v.PlayInfo.HLSURL != "" {
		proto := "m3u8"
		if !strings.Contains(v.PlayInfo.HLSURL, ".m3u8") {
			proto = "https"
		}
		info.Formats = append(info.Formats, model.Format{
			ID:       "weverse-hls",
			URL:      v.PlayInfo.HLSURL,
			Ext:      "mp4",
			Protocol: proto,
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	for i, s := range v.PlayInfo.Videos {
		if s.URL == "" {
			continue
		}
		info.Formats = append(info.Formats, model.Format{
			ID:       fmt.Sprintf("weverse-%d", i),
			URL:      s.URL,
			Ext:      "mp4",
			Protocol: "https",
			Width:    s.Width,
			Height:   s.Height,
			HasVideo: true,
			HasAudio: true,
			Quality:  10000 + s.Height,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки Weverse %s не найдены", id)
	}
	return info, nil
}
