// Package tnaflix — экстрактор TNAFlix tnaflix.com (1-to-1 аналог yt_dlp/extractor/tnaflix.py).
package tnaflix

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

func (e *Extractor) Name() string { return "tnaflix" }

func (e *Extractor) Domains() []string {
	return []string{"tnaflix.com", "www.tnaflix.com"}
}

var reTNAID = regexp.MustCompile(`/video(\d+)|/embed/(\d+)`)
var reTNAConfig = regexp.MustCompile(`config=([^&"']+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reTNAID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reTNAID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID TNAFlix из %s", u)
	}
	id := m[1]
	if id == "" {
		id = m[2]
	}
	page, err := opts.Client.GetContext(ctx, u.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("загрузка TNAFlix: %w", err)
	}
	cm := reTNAConfig.FindSubmatch(page)
	if cm == nil {
		return nil, fmt.Errorf("XML-конфиг TNAFlix %s не найден", id)
	}
	cfgURL, err := url.QueryUnescape(string(cm[1]))
	if err != nil {
		cfgURL = string(cm[1])
	}
	raw, err := opts.Client.GetContext(ctx, cfgURL, nil)
	if err != nil {
		return nil, fmt.Errorf("TNAFlix XML: %w", err)
	}
	return ParseConfigXML(raw, id, u.String())
}

type tnaXML struct {
	Items []struct {
		Res  string `xml:"res"`
		Link string `xml:"videoLink"`
	} `xml:"videoConfig>quality>item"`
}

// ParseConfigXML разбирает XML-конфигурацию потоков TNAFlix.
func ParseConfigXML(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	var doc tnaXML
	if err := xml.Unmarshal(data, &doc); err != nil {
		return nil, fmt.Errorf("разбор XML TNAFlix: %w", err)
	}
	info := &model.VideoInfo{
		ID:         id,
		Title:      "TNAFlix " + id,
		AgeLimit:   18,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "tnaflix",
	}
	for i, item := range doc.Items {
		if item.Link == "" {
			continue
		}
		fid := item.Res
		if fid == "" {
			fid = fmt.Sprintf("mp4-%d", i)
		}
		info.Formats = append(info.Formats, model.Format{
			ID:       fid,
			URL:      item.Link,
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720 - i*100,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки TNAFlix %s не найдены", id)
	}
	return info, nil
}
