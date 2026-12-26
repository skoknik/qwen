// Package camtasia — экстрактор TechSmith Camtasia Smart Player (1-to-1 аналог yt_dlp/extractor/camtasia.py).
package camtasia

import (
	"context"
	"encoding/xml"
	"fmt"
	"net/url"
	"path"
	"regexp"

	"github.com/godl/godl/internal/extractor"
	"github.com/godl/godl/internal/model"
)

func init() { extractor.Register(&Extractor{}) }

type Extractor struct{}

func (e *Extractor) Name() string { return "camtasia" }

func (e *Extractor) Domains() []string {
	return []string{"camtasia.com", "techsmith.com"}
}

var reCamtasiaConfig = regexp.MustCompile(`_config\.xml$`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reCamtasiaConfig.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	raw, err := opts.Client.GetContext(ctx, u.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("Camtasia XML: %w", err)
	}
	baseURL := u.Scheme + "://" + u.Host + path.Dir(u.Path) + "/"
	return ParseConfigXML(raw, baseURL, u.String())
}

type camtasiaXML struct {
	Title    string `xml:"title"`
	Playlist struct {
		Files []struct {
			URI    string  `xml:"uri"`
			Width  int     `xml:"width"`
			Height int     `xml:"height"`
			Dur    float64 `xml:"duration"`
		} `xml:"array>fileset>video1>uri"`
		Entries []struct {
			URI    string  `xml:"uri"`
			Width  int     `xml:"width"`
			Height int     `xml:"height"`
			Dur    float64 `xml:"duration"`
		} `xml:"file"`
	} `xml:"playlist"`
}

// ParseConfigXML разбирает XML конфигурацию TechSmith Camtasia Smart Player.
func ParseConfigXML(data []byte, baseURL, pageURL string) (*model.VideoInfo, error) {
	var cfg camtasiaXML
	if err := xml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("разбор XML Camtasia: %w", err)
	}
	title := cfg.Title
	if title == "" {
		title = "Camtasia Presentation"
	}
	info := &model.VideoInfo{
		ID:         path.Base(pageURL),
		Title:      title,
		Uploader:   "Camtasia",
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "camtasia",
	}
	for i, f := range cfg.Playlist.Entries {
		if f.URI == "" {
			continue
		}
		if info.Duration == 0 && f.Dur > 0 {
			info.Duration = f.Dur
		}
		mediaURL := f.URI
		if len(mediaURL) < 4 || mediaURL[:4] != "http" {
			mediaURL = baseURL + mediaURL
		}
		q := f.Height * 10
		if q == 0 {
			q = 10720
		}
		info.Formats = append(info.Formats, model.Format{
			ID: fmt.Sprintf("f-%d", i), URL: mediaURL,
			Ext: "mp4", Protocol: "https", Width: f.Width, Height: f.Height,
			HasVideo: true, HasAudio: true, Quality: q,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("видеофайлы Camtasia не найдены")
	}
	return info, nil
}
