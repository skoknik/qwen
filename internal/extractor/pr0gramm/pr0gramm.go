// Package pr0gramm — экстрактор pr0gramm pr0gramm.com (1-to-1 аналог yt_dlp/extractor/pr0gramm.py).
package pr0gramm

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"path"
	"regexp"
	"strings"

	"github.com/godl/godl/internal/extractor"
	"github.com/godl/godl/internal/model"
)

func init() { extractor.Register(&Extractor{}) }

type Extractor struct{}

func (e *Extractor) Name() string { return "pr0gramm" }

func (e *Extractor) Domains() []string {
	return []string{"pr0gramm.com", "www.pr0gramm.com"}
}

var rePr0grammID = regexp.MustCompile(`/(?:new|top|user/[^/]+/(?:uploads|likes))/(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return rePr0grammID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "pr0gramm"
	if m := rePr0grammID.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := fmt.Sprintf("https://pr0gramm.com/api/items/get?id=%s", url.QueryEscape(id))
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("pr0gramm: %w", err)
	}
	return ParseItemsJSON(raw, id, u.String())
}

type pr0grammResp struct {
	Items []struct {
		ID      int    `json:"id"`
		Image   string `json:"image"`
		Thumb   string `json:"thumb"`
		User    string `json:"user"`
		Width   int    `json:"width"`
		Height  int    `json:"height"`
		Audio   bool   `json:"audio"`
		Created int64  `json:"created"`
	} `json:"items"`
}

// ParseItemsJSON разбирает JSON-ответ API pr0gramm.com.
func ParseItemsJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var resp pr0grammResp
	if err := json.Unmarshal([]byte(raw), &resp); err != nil {
		return nil, fmt.Errorf("разбор JSON pr0gramm: %w", err)
	}
	if len(resp.Items) == 0 || strings.TrimSpace(resp.Items[0].Image) == "" {
		return nil, fmt.Errorf("медиафайл pr0gramm %s не найден", id)
	}
	item := resp.Items[0]
	mediaURL := "https://vid.pr0gramm.com/" + strings.TrimPrefix(item.Image, "/")
	ext := strings.TrimPrefix(strings.ToLower(path.Ext(item.Image)), ".")
	if ext == "" {
		ext = "mp4"
	}
	thumb := ""
	if item.Thumb != "" {
		thumb = "https://thumb.pr0gramm.com/" + strings.TrimPrefix(item.Thumb, "/")
	}
	return &model.VideoInfo{
		ID:         id,
		Title:      fmt.Sprintf("pr0gramm-%s by %s", id, item.User),
		Uploader:   item.User,
		Thumbnail:  thumb,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "pr0gramm",
		Formats: []model.Format{{
			ID:       "pr0gramm-" + ext,
			URL:      mediaURL,
			Ext:      ext,
			Width:    item.Width,
			Height:   item.Height,
			Protocol: "https",
			HasVideo: true,
			HasAudio: item.Audio,
			Quality:  10720,
		}},
	}, nil
}
