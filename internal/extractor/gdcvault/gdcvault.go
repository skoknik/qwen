// Package gdcvault — экстрактор GDC Vault gdcvault.com (1-to-1 аналог yt_dlp/extractor/gdcvault.py).
package gdcvault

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

func (e *Extractor) Name() string { return "gdcvault" }

func (e *Extractor) Domains() []string {
	return []string{"gdcvault.com", "www.gdcvault.com"}
}

var reGDCID = regexp.MustCompile(`/play/(\d+)`)
var reGDCXML = regexp.MustCompile(`xml=([^&"']+\.xml)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reGDCID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reGDCID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID GDC Vault из %s", u)
	}
	id := m[1]
	page, err := opts.Client.GetContext(ctx, u.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("загрузка GDC Vault: %w", err)
	}
	xm := reGDCXML.FindSubmatch(page)
	if xm == nil {
		return nil, fmt.Errorf("XML манифест GDC Vault %s не найден", id)
	}
	xmlURL := "https://www.gdcvault.com/xml/" + string(xm[1])
	raw, err := opts.Client.GetContext(ctx, xmlURL, nil)
	if err != nil {
		return nil, fmt.Errorf("GDC Vault XML: %w", err)
	}
	return ParseSessionXML(raw, id, u.String())
}

type gdcXML struct {
	Metadata struct {
		Title   string `xml:"title"`
		Speaker string `xml:"speaker"`
		HLS     string `xml:"MBRVideo>stream"`
		MP4     string `xml:"MP4Video"`
	} `xml:"metadata"`
}

// ParseSessionXML разбирает XML-манифест доклада GDC Vault.
func ParseSessionXML(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	var doc gdcXML
	if err := xml.Unmarshal(data, &doc); err != nil {
		return nil, fmt.Errorf("разбор XML GDC Vault: %w", err)
	}
	info := &model.VideoInfo{
		ID:         id,
		Title:      doc.Metadata.Title,
		Uploader:   doc.Metadata.Speaker,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "gdcvault",
	}
	if doc.Metadata.HLS != "" {
		info.Formats = append(info.Formats, model.Format{
			ID:       "hls",
			URL:      doc.Metadata.HLS,
			Ext:      "mp4",
			Protocol: "m3u8",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	if doc.Metadata.MP4 != "" {
		info.Formats = append(info.Formats, model.Format{
			ID:       "mp4",
			URL:      doc.Metadata.MP4,
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки GDC Vault %s не найдены", id)
	}
	return info, nil
}
