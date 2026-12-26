// Package bbc — экстрактор BBC iPlayer / BBC Media (1-to-1 аналог yt_dlp/extractor/bbc.py).
package bbc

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

func (e *Extractor) Name() string { return "bbc" }

func (e *Extractor) Domains() []string {
	return []string{"bbc.co.uk", "bbc.com"}
}

var reVPID = regexp.MustCompile(`/(?:programmes|iplayer/episode|sounds/play|news/videos)/([a-z0-9]{8,})`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reVPID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reVPID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь PID BBC из %s", u)
	}
	pid := m[1]
	msURL := "https://open.live.bbc.co.uk/mediaselector/6/select/version/2.0/mediaset/pc/vpid/" + pid + "/format/json"
	raw, err := opts.Client.GetContext(ctx, msURL, nil)
	if err != nil {
		return nil, fmt.Errorf("BBC MediaSelector API: %w", err)
	}
	return ParseMediaSelector(raw, pid, u.String())
}

type bbcMediaSelector struct {
	Media []struct {
		Bitrate    string `json:"bitrate"`
		Width      int    `json:"width"`
		Height     int    `json:"height"`
		Kind       string `json:"kind"`
		Connection []struct {
			Href             string `json:"href"`
			TransferFormat   string `json:"transferFormat"`
			Protocol         string `json:"protocol"`
			Supplier         string `json:"supplier"`
		} `json:"connection"`
	} `json:"media"`
}

// ParseMediaSelector разбирает ответ open.live.bbc.co.uk/mediaselector/6/.../format/json.
func ParseMediaSelector(data []byte, pid, pageURL string) (*model.VideoInfo, error) {
	var ms bbcMediaSelector
	if err := json.Unmarshal(data, &ms); err != nil {
		return nil, fmt.Errorf("разбор JSON BBC: %w", err)
	}
	info := &model.VideoInfo{
		ID:         pid,
		Title:      "BBC " + pid,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "bbc",
	}
	for i, m := range ms.Media {
		isAudio := strings.EqualFold(m.Kind, "audio")
		for j, c := range m.Connection {
			if c.Href == "" {
				continue
			}
			proto := "https"
			if strings.EqualFold(c.TransferFormat, "hls") || strings.Contains(c.Href, ".m3u8") {
				proto = "m3u8"
			} else if strings.EqualFold(c.TransferFormat, "dash") || strings.Contains(c.Href, ".mpd") {
				proto = "dash"
			}
			ext := "mp4"
			if isAudio {
				ext = "m4a"
			}
			info.Formats = append(info.Formats, model.Format{
				ID:       fmt.Sprintf("%s-%d-%d", c.TransferFormat, i, j),
				URL:      c.Href,
				Ext:      ext,
				Protocol: proto,
				Width:    m.Width,
				Height:   m.Height,
				HasVideo: !isAudio,
				HasAudio: true,
				Quality:  10000 + m.Height,
				Label:    c.Supplier + " " + c.TransferFormat,
			})
		}
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки BBC %s не найдены", pid)
	}
	return info, nil
}
