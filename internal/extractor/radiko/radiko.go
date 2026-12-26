// Package radiko — экстрактор radiko.jp (1-to-1 аналог yt_dlp/extractor/radiko.py).
package radiko

import (
	"context"
	"encoding/xml"
	"fmt"
	"net/url"
	"regexp"

	"github.com/godl/godl/internal/extractor"
	"github.com/godl/godl/internal/model"
)

func init() { extractor.Register(&Extractor{}) }

type Extractor struct{}

func (e *Extractor) Name() string { return "radiko" }

func (e *Extractor) Domains() []string {
	return []string{"radiko.jp", "www.radiko.jp"}
}

var reRadikoStation = regexp.MustCompile(`/(?:live|ts)/([A-Z0-9_-]+)(?:/(\d{14}))?`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reRadikoStation.MatchString(u.Path) || reRadikoStation.MatchString(u.Fragment)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	target := u.Fragment
	if target == "" {
		target = u.Path
	}
	m := reRadikoStation.FindStringSubmatch(target)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь станцию Radiko из %s", u)
	}
	station := m[1]
	apiURL := "https://radiko.jp/v2/station/stream_smh_multi/" + station + ".xml"
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("Radiko stream XML: %w", err)
	}
	return ParseStreamXML(raw, station, u.String())
}

type radikoURLs struct {
	URLs []struct {
		TimeFree int    `xml:"timefree,attr"`
		Playlist string `xml:"playlist_create_url"`
	} `xml:"url"`
}

// ParseStreamXML разбирает XML stream_smh_multi/<station>.xml Radiko.
func ParseStreamXML(data []byte, station, pageURL string) (*model.VideoInfo, error) {
	var doc radikoURLs
	if err := xml.Unmarshal(data, &doc); err != nil {
		return nil, fmt.Errorf("разбор XML Radiko: %w", err)
	}
	info := &model.VideoInfo{
		ID:         station,
		Title:      "Radiko " + station,
		Uploader:   station,
		IsLive:     true,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "radiko",
	}
	for i, u := range doc.URLs {
		if u.Playlist == "" {
			continue
		}
		info.Formats = append(info.Formats, model.Format{
			ID:       fmt.Sprintf("radiko-%d", i),
			URL:      u.Playlist,
			Ext:      "m4a",
			Protocol: "m3u8",
			HasVideo: false,
			HasAudio: true,
			Quality:  64,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки Radiko %s не найдены", station)
	}
	return info, nil
}
