// Package bundestag — экстрактор Deutscher Bundestag bundestag.de (1-to-1 аналог yt_dlp/extractor/bundestag.py).
package bundestag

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

func (e *Extractor) Name() string { return "bundestag" }

func (e *Extractor) Domains() []string {
	return []string{"bundestag.de", "www.bundestag.de", "dbtg.tv"}
}

var reBTID = regexp.MustCompile(`(?:videoid=|/cvid/)(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reBTID.MatchString(u.Path) || reBTID.MatchString(u.RawQuery)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reBTID.FindStringSubmatch(u.Path + "?" + u.RawQuery)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID Bundestag из %s", u)
	}
	id := m[1]
	xmlURL := "https://webtv.bundestag.de/player/macros/_v_q_100_de/_s_ondemand/_x_s-144277506/bttv/od_player.xml?content=" + id
	raw, err := opts.Client.GetContext(ctx, xmlURL, nil)
	if err != nil {
		return nil, fmt.Errorf("Bundestag XML: %w", err)
	}
	return ParseMediaXML(raw, id, u.String())
}

type btXML struct {
	Title   string `xml:"title"`
	HLS     string `xml:"hlsUrl"`
	Streams []struct {
		Quality string `xml:"quality"`
		URL     string `xml:"url"`
	} `xml:"streams>stream"`
}

// ParseMediaXML разбирает XML-манифест Deutscher Bundestag WebTV.
func ParseMediaXML(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	var doc btXML
	if err := xml.Unmarshal(data, &doc); err != nil {
		return nil, fmt.Errorf("разбор XML Bundestag: %w", err)
	}
	info := &model.VideoInfo{
		ID:         id,
		Title:      doc.Title,
		Uploader:   "Deutscher Bundestag",
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "bundestag",
	}
	if doc.HLS != "" {
		info.Formats = append(info.Formats, model.Format{
			ID:       "hls",
			URL:      doc.HLS,
			Ext:      "mp4",
			Protocol: "m3u8",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	for i, s := range doc.Streams {
		if s.URL == "" {
			continue
		}
		fid := s.Quality
		if fid == "" {
			fid = fmt.Sprintf("mp4-%d", i)
		}
		info.Formats = append(info.Formats, model.Format{
			ID:       fid,
			URL:      s.URL,
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720 - i*100,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки Bundestag %s не найдены", id)
	}
	return info, nil
}
