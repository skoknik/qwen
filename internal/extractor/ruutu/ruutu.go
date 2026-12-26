// Package ruutu — экстрактор Ruutu (Финляндия) ruutu.fi (1-to-1 аналог yt_dlp/extractor/ruutu.py).
package ruutu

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

func (e *Extractor) Name() string { return "ruutu" }

func (e *Extractor) Domains() []string {
	return []string{"ruutu.fi", "www.ruutu.fi", "supla.fi", "www.supla.fi"}
}

var reRuutuID = regexp.MustCompile(`/(?:video|ohjelmat/[^/]+|audio)/(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reRuutuID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reRuutuID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID Ruutu из %s", u)
	}
	apiURL := "https://gatling.nelonenmedia.fi/media-xml-cache?id=" + m[1]
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("Ruutu XML API: %w", err)
	}
	return ParseMediaXML(raw, m[1], u.String())
}

type ruutuXML struct {
	Clip struct {
		ProgramName string  `xml:"ProgramName"`
		EpisodeName string  `xml:"EpisodeName"`
		Description string  `xml:"Description"`
		Length      float64 `xml:"Length"`
		Image       string  `xml:"Image"`
		MediaFiles  struct {
			AppleMediaFile string `xml:"AppleMediaFile"`
			AndroidFile    string `xml:"AndroidMediaFile"`
		} `xml:"MediaFiles"`
	} `xml:"Clip"`
}

// ParseMediaXML разбирает XML gatling.nelonenmedia.fi для Ruutu.
func ParseMediaXML(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	var x ruutuXML
	if err := xml.Unmarshal(data, &x); err != nil {
		return nil, fmt.Errorf("разбор XML Ruutu: %w", err)
	}
	title := x.Clip.EpisodeName
	if title == "" {
		title = x.Clip.ProgramName
	}
	info := &model.VideoInfo{
		ID:          id,
		Title:       title,
		Series:      x.Clip.ProgramName,
		Description: x.Clip.Description,
		Duration:    x.Clip.Length,
		Thumbnail:   x.Clip.Image,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "ruutu",
	}
	if x.Clip.MediaFiles.AppleMediaFile != "" {
		info.Formats = append(info.Formats, model.Format{
			ID: "hls", URL: x.Clip.MediaFiles.AppleMediaFile, ManifestURL: x.Clip.MediaFiles.AppleMediaFile,
			Ext: "mp4", Protocol: "m3u8", HasVideo: true, HasAudio: true, Quality: 10800,
		})
	}
	if x.Clip.MediaFiles.AndroidFile != "" {
		info.Formats = append(info.Formats, model.Format{
			ID: "mp4", URL: x.Clip.MediaFiles.AndroidFile,
			Ext: "mp4", Protocol: "https", HasVideo: true, HasAudio: true, Quality: 10720,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки Ruutu %s не найдены", id)
	}
	return info, nil
}
