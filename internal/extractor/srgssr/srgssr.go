// Package srgssr — экстрактор SRG SSR (SRF, RTS, RSI, RTR, SWI) (1-to-1 аналог yt_dlp/extractor/srgssr.py).
package srgssr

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

func (e *Extractor) Name() string { return "srgssr" }

func (e *Extractor) Domains() []string {
	return []string{"srf.ch", "rts.ch", "rsi.ch", "rtr.ch", "swissinfo.ch"}
}

var reSRGURN = regexp.MustCompile(`urn:(srf|rts|rsi|rtr|swi):(video|audio):([a-zA-Z0-9-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reSRGURN.MatchString(u.String()) || u.Query().Get("urn") != "" || strings.Contains(u.Path, "/play/")
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	urn := u.Query().Get("urn")
	if urn == "" {
		if m := reSRGURN.FindString(u.String()); m != "" {
			urn = m
		}
	}
	if urn == "" {
		return nil, fmt.Errorf("не удалось извлечь URN SRG SSR из %s", u)
	}
	apiURL := "https://il.srgssr.ch/integrationlayer/2.0/mediaComposition/byUrn/" + url.PathEscape(urn) + ".json"
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("SRG SSR IL API: %w", err)
	}
	return ParseMediaComposition(raw, urn, u.String())
}

type srgComposition struct {
	ChapterList []struct {
		ID           string `json:"id"`
		Title        string `json:"title"`
		Description  string `json:"description"`
		Duration     int    `json:"duration"`
		ImageURL     string `json:"imageUrl"`
		ResourceList []struct {
			URL      string `json:"url"`
			Protocol string `json:"protocol"`
			Quality  string `json:"quality"`
			MimeType string `json:"mimeType"`
		} `json:"resourceList"`
	} `json:"chapterList"`
}

// ParseMediaComposition разбирает JSON SRG SSR Integration Layer 2.0.
func ParseMediaComposition(data []byte, urn, pageURL string) (*model.VideoInfo, error) {
	var c srgComposition
	if err := json.Unmarshal(data, &c); err != nil {
		return nil, fmt.Errorf("разбор JSON SRG SSR: %w", err)
	}
	if len(c.ChapterList) == 0 {
		return nil, fmt.Errorf("главы SRG SSR %s не найдены", urn)
	}
	ch := c.ChapterList[0]
	id := ch.ID
	if id == "" {
		id = urn
	}
	dur := ch.Duration
	if dur > 10000 {
		dur = dur / 1000
	}
	info := &model.VideoInfo{
		ID:          id,
		Title:       ch.Title,
		Description: ch.Description,
		Duration:    dur,
		Thumbnail:   ch.ImageURL,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "srgssr",
	}
	for i, r := range ch.ResourceList {
		if r.URL == "" {
			continue
		}
		proto := "https"
		ext := "mp4"
		if strings.EqualFold(r.Protocol, "HLS") || strings.Contains(r.URL, ".m3u8") {
			proto = "m3u8"
		} else if strings.EqualFold(r.Protocol, "DASH") || strings.Contains(r.URL, ".mpd") {
			proto = "dash"
		}
		if strings.Contains(r.MimeType, "audio") {
			ext = "mp3"
		}
		q := 10720
		if strings.EqualFold(r.Quality, "HD") {
			q = 11080
		}
		info.Formats = append(info.Formats, model.Format{
			ID:       fmt.Sprintf("srg-%d", i),
			URL:      r.URL,
			Ext:      ext,
			Protocol: proto,
			HasVideo: ext != "mp3",
			HasAudio: true,
			Quality:  q,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки SRG SSR %s не найдены", id)
	}
	return info, nil
}
