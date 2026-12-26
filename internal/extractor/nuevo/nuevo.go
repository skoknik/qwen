// Package nuevo — базовый экстрактор плеера Nuevo (1-to-1 аналог yt_dlp/extractor/nuevo.py).
package nuevo

import (
	"context"
	"encoding/xml"
	"fmt"
	"net/url"
	"regexp"
	"strconv"
	"strings"

	"github.com/godl/godl/internal/extractor"
	"github.com/godl/godl/internal/model"
)

func init() { extractor.Register(&Extractor{}) }

type Extractor struct{}

func (e *Extractor) Name() string { return "nuevo" }

func (e *Extractor) Domains() []string {
	return []string{"nuevodevel.com", "www.nuevodevel.com"}
}

var reNuevoConfig = regexp.MustCompile(`/(?:nuevo|player)/config(?:/([A-Za-z0-9_-]+))?`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reNuevoConfig.MatchString(u.Path) || strings.HasSuffix(strings.ToLower(u.Path), "nuevo_config.xml")
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "nuevo"
	if m := reNuevoConfig.FindStringSubmatch(u.Path); m != nil && m[1] != "" {
		id = m[1]
	}
	raw, err := extractor.DownloadWebpage(ctx, u.String(), opts, nil)
	if err != nil {
		return nil, fmt.Errorf("Nuevo: %w", err)
	}
	return ParseConfigXML(raw, id, u.String())
}

type nuevoConfig struct {
	Title    string `xml:"title"`
	Image    string `xml:"image"`
	Duration string `xml:"duration"`
	File     string `xml:"file"`
	FileHD   string `xml:"filehd"`
	HLS      string `xml:"hls"`
}

// ParseConfigXML разбирает XML-конфигурацию видеоплеера Nuevo.
func ParseConfigXML(raw, id, pageURL string) (*model.VideoInfo, error) {
	var cfg nuevoConfig
	if err := xml.Unmarshal([]byte(raw), &cfg); err != nil {
		return nil, fmt.Errorf("разбор XML Nuevo: %w", err)
	}
	var formats []model.Format
	if u := strings.TrimSpace(cfg.HLS); u != "" {
		formats = append(formats, model.Format{
			ID:       "nuevo-hls",
			URL:      u,
			Ext:      "m3u8",
			Protocol: "m3u8_native",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	if u := strings.TrimSpace(cfg.FileHD); u != "" {
		formats = append(formats, model.Format{
			ID:       "nuevo-hd",
			URL:      u,
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		})
	}
	if u := strings.TrimSpace(cfg.File); u != "" {
		formats = append(formats, model.Format{
			ID:       "nuevo-sd",
			URL:      u,
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10480,
		})
	}
	if len(formats) == 0 {
		return nil, fmt.Errorf("потоки Nuevo %s не найдены", id)
	}
	dur, _ := strconv.ParseFloat(strings.TrimSpace(cfg.Duration), 64)
	title := strings.TrimSpace(cfg.Title)
	if title == "" {
		title = "Nuevo " + id
	}
	return &model.VideoInfo{
		ID:         id,
		Title:      title,
		Thumbnail:  strings.TrimSpace(cfg.Image),
		Duration:   dur,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "nuevo",
		Formats:    formats,
	}, nil
}
