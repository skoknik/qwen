// Package tunein — экстрактор TuneIn Radio tunein.com (1-to-1 аналог yt_dlp/extractor/tunein.py).
package tunein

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

func (e *Extractor) Name() string { return "tunein" }

func (e *Extractor) Domains() []string {
	return []string{"tunein.com", "www.tunein.com", "tun.in"}
}

var reTuneInID = regexp.MustCompile(`-(s\d+|t\d+|p\d+)/?$`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reTuneInID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reTuneInID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID TuneIn из %s", u)
	}
	id := m[1]
	apiURL := "https://opml.radiotime.com/Tune.ashx?render=json&formats=mp3,aac,ogg,hls&id=" + url.QueryEscape(id)
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("TuneIn opml API: %w", err)
	}
	return ParseTuneJSON(raw, id, u.String())
}

type tuneInResp struct {
	Head struct {
		Status string `json:"status"`
		Title  string `json:"title"`
	} `json:"head"`
	Body []struct {
		Element   string  `json:"element"`
		URL       string  `json:"url"`
		MediaType string  `json:"media_type"`
		Bitrate   float64 `json:"bitrate"`
		IsDirect  bool    `json:"is_direct"`
	} `json:"body"`
}

// ParseTuneJSON разбирает ответ opml.radiotime.com/Tune.ashx?render=json.
func ParseTuneJSON(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	var resp tuneInResp
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("разбор JSON TuneIn: %w", err)
	}
	title := resp.Head.Title
	if title == "" {
		title = "TuneIn " + id
	}
	isLive := strings.HasPrefix(id, "s")
	info := &model.VideoInfo{
		ID:         id,
		Title:      title,
		IsLive:     isLive,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "tunein",
	}
	for i, item := range resp.Body {
		if item.URL == "" {
			continue
		}
		ext := item.MediaType
		if ext == "" {
			ext = "mp3"
		}
		proto := "https"
		if ext == "hls" || strings.Contains(item.URL, ".m3u8") {
			proto = "m3u8"
			ext = "m4a"
		}
		q := int(item.Bitrate)
		if q == 0 {
			q = 128
		}
		info.Formats = append(info.Formats, model.Format{
			ID:       fmt.Sprintf("tunein-%d", i),
			URL:      item.URL,
			Ext:      ext,
			Protocol: proto,
			ABR:      item.Bitrate,
			HasVideo: false,
			HasAudio: true,
			Quality:  q,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки TuneIn %s не найдены", id)
	}
	return info, nil
}
