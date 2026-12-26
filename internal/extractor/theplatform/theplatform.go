// Package theplatform — экстрактор thePlatform link.theplatform.com / player.theplatform.com (1-to-1 аналог yt_dlp/extractor/theplatform.py).
package theplatform

import (
	"context"
	"encoding/xml"
	"fmt"
	"net/url"
	"regexp"
	"strings"

	"github.com/godl/godl/internal/extractor"
	"github.com/godl/godl/internal/model"
)

func init() { extractor.Register(&Extractor{}) }

type Extractor struct{}

func (e *Extractor) Name() string { return "theplatform" }

func (e *Extractor) Domains() []string {
	return []string{"link.theplatform.com", "player.theplatform.com"}
}

var reThePlatformID = regexp.MustCompile(`/(?:s|p)/[^/]+/(?:media/)?(?:guid/\d+/)?([a-zA-Z0-9_-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reThePlatformID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reThePlatformID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID thePlatform из %s", u)
	}
	id := m[1]
	smilURL := u.String()
	if !strings.Contains(smilURL, "format=SMIL") {
		sep := "?"
		if strings.Contains(smilURL, "?") {
			sep = "&"
		}
		smilURL += sep + "format=SMIL&Tracking=true&mbr=true"
	}
	raw, err := opts.Client.GetContext(ctx, smilURL, nil)
	if err != nil {
		return nil, fmt.Errorf("thePlatform SMIL: %w", err)
	}
	return ParseSMIL(raw, id, u.String())
}

type tpSMIL struct {
	Body struct {
		Seq struct {
			Switch struct {
				Videos []tpVideo `xml:"video"`
			} `xml:"switch"`
			Videos []tpVideo `xml:"video"`
		} `xml:"seq"`
	} `xml:"body"`
}

type tpVideo struct {
	Src      string `xml:"src,attr"`
	Title    string `xml:"title,attr"`
	Abstract string `xml:"abstract,attr"`
	Width    int    `xml:"width,attr"`
	Height   int    `xml:"height,attr"`
}

// ParseSMIL разбирает SMIL XML-манифест thePlatform.
func ParseSMIL(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	var doc tpSMIL
	if err := xml.Unmarshal(data, &doc); err != nil {
		return nil, fmt.Errorf("разбор SMIL thePlatform: %w", err)
	}
	videos := append([]tpVideo{}, doc.Body.Seq.Switch.Videos...)
	videos = append(videos, doc.Body.Seq.Videos...)
	info := &model.VideoInfo{
		ID:         id,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "theplatform",
	}
	for i, v := range videos {
		if v.Src == "" {
			continue
		}
		if info.Title == "" && v.Title != "" {
			info.Title = v.Title
		}
		if info.Description == "" && v.Abstract != "" {
			info.Description = v.Abstract
		}
		proto := "https"
		if strings.Contains(v.Src, ".m3u8") {
			proto = "m3u8"
		} else if strings.Contains(v.Src, ".mpd") {
			proto = "dash"
		}
		info.Formats = append(info.Formats, model.Format{
			ID:       fmt.Sprintf("tp-%d", i),
			URL:      v.Src,
			Ext:      "mp4",
			Protocol: proto,
			Width:    v.Width,
			Height:   v.Height,
			HasVideo: true,
			HasAudio: true,
			Quality:  10000 + v.Height,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки thePlatform %s не найдены", id)
	}
	return info, nil
}
