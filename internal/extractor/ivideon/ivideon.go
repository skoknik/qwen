// Package ivideon — экстрактор Ivideon TV open.ivideon.com (1-to-1 аналог yt_dlp/extractor/ivideon.py).
package ivideon

import (
	"context"
	"fmt"
	"net/url"
	"regexp"

	"github.com/godl/godl/internal/extractor"
	"github.com/godl/godl/internal/model"
)

func init() { extractor.Register(&Extractor{}) }

type Extractor struct{}

func (e *Extractor) Name() string { return "ivideon" }

func (e *Extractor) Domains() []string {
	return []string{"open.ivideon.com", "ivideon.com", "www.ivideon.com"}
}

var reIvideonCam = regexp.MustCompile(`/(?:embed/v2/\?server=|tv/camera/)([0-9a-f-]+)/(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	if u.Query().Get("server") != "" && u.Query().Get("camera") != "" {
		return true
	}
	return reIvideonCam.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	server := u.Query().Get("server")
	camera := u.Query().Get("camera")
	if server == "" || camera == "" {
		if m := reIvideonCam.FindStringSubmatch(u.Path); m != nil {
			server, camera = m[1], m[2]
		}
	}
	if server == "" {
		return nil, fmt.Errorf("Ivideon: идентификатор сервера камеры не найден")
	}
	if camera == "" {
		camera = "0"
	}
	return BuildCameraInfo(server, camera, u.String()), nil
}

// BuildCameraInfo формирует VideoInfo с live-потоками камеры Ivideon.
func BuildCameraInfo(server, camera, pageURL string) *model.VideoInfo {
	id := server + "/" + camera
	return &model.VideoInfo{
		ID:         id,
		Title:      "Ivideon Camera " + id,
		IsLive:     true,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "ivideon",
		Formats: []model.Format{
			{
				ID:       "ivideon-hd",
				URL:      fmt.Sprintf("https://streaming.ivideon.com/flv/live?server=%s&camera=%s&q=2", url.QueryEscape(server), url.QueryEscape(camera)),
				Ext:      "flv",
				Protocol: "https",
				HasVideo: true,
				HasAudio: true,
				Quality:  10720,
			},
			{
				ID:       "ivideon-sd",
				URL:      fmt.Sprintf("https://streaming.ivideon.com/flv/live?server=%s&camera=%s&q=1", url.QueryEscape(server), url.QueryEscape(camera)),
				Ext:      "flv",
				Protocol: "https",
				HasVideo: true,
				HasAudio: true,
				Quality:  10480,
			},
		},
	}
}
