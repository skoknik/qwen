// Package videa — экстрактор Videa (Венгрия) videa.hu (1-to-1 аналог yt_dlp/extractor/videa.py).
package videa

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

func (e *Extractor) Name() string { return "videa" }

func (e *Extractor) Domains() []string {
	return []string{"videa.hu", "www.videa.hu"}
}

var reVideaID = regexp.MustCompile(`(?:-([a-zA-Z0-9]{16})|/player\?v=([a-zA-Z0-9]{16}))`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reVideaID.MatchString(u.Path) || u.Query().Get("v") != ""
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := u.Query().Get("v")
	if id == "" {
		if m := reVideaID.FindStringSubmatch(u.Path); m != nil {
			id = m[1]
			if id == "" {
				id = m[2]
			}
		}
	}
	if id == "" {
		return nil, fmt.Errorf("не удалось извлечь ID Videa из %s", u)
	}
	apiURL := "https://videa.hu/player/xml?v=" + id
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("Videa XML API: %w", err)
	}
	return ParsePlayerXML(raw, id, u.String())
}

type videaXML struct {
	Video struct {
		Title    string  `xml:"title"`
		Duration float64 `xml:"duration"`
		Poster   string  `xml:"poster_src"`
	} `xml:"video"`
	VideoSources struct {
		Sources []struct {
			Name   string `xml:"name,attr"`
			Width  int    `xml:"width,attr"`
			Height int    `xml:"height,attr"`
			URL    string `xml:",chardata"`
		} `xml:"video_source"`
	} `xml:"video_sources"`
}

// ParsePlayerXML разбирает XML плеера Videa.hu.
func ParsePlayerXML(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var doc videaXML
	if err := xml.Unmarshal(data, &doc); err != nil {
		return nil, fmt.Errorf("разбор XML Videa: %w", err)
	}
	info := &model.VideoInfo{
		ID:         fallbackID,
		Title:      doc.Video.Title,
		Duration:   doc.Video.Duration,
		Thumbnail:  doc.Video.Poster,
		Uploader:   "Videa",
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "videa",
	}
	for i, s := range doc.VideoSources.Sources {
		if s.URL == "" {
			continue
		}
		fid := s.Name
		if fid == "" {
			fid = fmt.Sprintf("src-%d", i)
		}
		q := s.Height * 10
		if q == 0 {
			q = 10720
		}
		info.Formats = append(info.Formats, model.Format{
			ID: fid, URL: s.URL,
			Ext: "mp4", Protocol: "https", Width: s.Width, Height: s.Height,
			HasVideo: true, HasAudio: true, Quality: q,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки Videa %s не найдены", fallbackID)
	}
	return info, nil
}
