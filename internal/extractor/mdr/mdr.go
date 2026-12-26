// Package mdr — экстрактор MDR mdr.de (1-to-1 аналог yt_dlp/extractor/mdr.py).
package mdr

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

func (e *Extractor) Name() string { return "mdr" }

func (e *Extractor) Domains() []string {
	return []string{"mdr.de", "www.mdr.de"}
}

var reMDRID = regexp.MustCompile(`/(?:video|audio)-(\d+)\.html`)
var reMDRXML = regexp.MustCompile(`dataURL['"]?\s*:\s*['"]([^'"]+-avCustom\.xml)['"]`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reMDRID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reMDRID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID MDR из %s", u)
	}
	page, err := opts.Client.GetContext(ctx, u.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("загрузка MDR: %w", err)
	}
	xm := reMDRXML.FindSubmatch(page)
	if xm == nil {
		return nil, fmt.Errorf("XML-манифест MDR %s не найден", m[1])
	}
	xmlURL := string(xm[1])
	if len(xmlURL) > 0 && xmlURL[0] == '/' {
		xmlURL = "https://www.mdr.de" + xmlURL
	}
	raw, err := opts.Client.GetContext(ctx, xmlURL, nil)
	if err != nil {
		return nil, fmt.Errorf("MDR XML: %w", err)
	}
	return ParseAVXML(raw, m[1], u.String())
}

type mdrAV struct {
	Title  string `xml:"title"`
	Assets []struct {
		ProfileName string `xml:"profileName"`
		Progressive string `xml:"progressiveDownloadUrl"`
		Adaptive    string `xml:"adaptiveHttpStreamingRedirectorUrl"`
		FrameWidth  int    `xml:"frameWidth"`
		FrameHeight int    `xml:"frameHeight"`
	} `xml:"assets>asset"`
}

// ParseAVXML разбирает avCustom.xml медиатеки MDR.
func ParseAVXML(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	var av mdrAV
	if err := xml.Unmarshal(data, &av); err != nil {
		return nil, fmt.Errorf("разбор XML MDR: %w", err)
	}
	info := &model.VideoInfo{
		ID:         id,
		Title:      av.Title,
		Uploader:   "MDR",
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "mdr",
	}
	for i, a := range av.Assets {
		if a.Adaptive != "" {
			info.Formats = append(info.Formats, model.Format{
				ID:       fmt.Sprintf("hls-%d", i),
				URL:      a.Adaptive,
				Ext:      "mp4",
				Protocol: "m3u8",
				HasVideo: true,
				HasAudio: true,
				Quality:  11080,
			})
		}
		if a.Progressive != "" {
			info.Formats = append(info.Formats, model.Format{
				ID:       fmt.Sprintf("mp4-%d", i),
				Label:    a.ProfileName,
				URL:      a.Progressive,
				Ext:      "mp4",
				Protocol: "https",
				Width:    a.FrameWidth,
				Height:   a.FrameHeight,
				HasVideo: true,
				HasAudio: true,
				Quality:  10000 + a.FrameHeight,
			})
		}
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки MDR %s не найдены", id)
	}
	return info, nil
}
