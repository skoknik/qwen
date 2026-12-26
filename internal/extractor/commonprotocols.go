// Обработка нестандартных протоколов rtmp://, rtmps://, mms://, rtsp://, view-source:
// (1-to-1 аналог yt_dlp/extractor/commonprotocols.py).
package extractor

import (
	"fmt"
	"net/url"
	"path/filepath"
	"strings"

	"github.com/godl/godl/internal/model"
)

// MatchCommonProtocol проверяет, относится ли URL к потоковым протоколам RTMP/RTSP/MMS.
func MatchCommonProtocol(raw string) (*model.VideoInfo, bool, error) {
	trimmed := strings.TrimSpace(raw)
	if strings.HasPrefix(strings.ToLower(trimmed), "view-source:") {
		return nil, true, fmt.Errorf("префикс view-source: не является видеоссылкой; уберите view-source: перед URL")
	}
	u, err := url.Parse(trimmed)
	if err != nil {
		return nil, false, nil
	}
	scheme := strings.ToLower(u.Scheme)
	switch scheme {
	case "rtmp", "rtmpe", "rtmpt", "rtmps", "rtsp", "rtsps", "mms", "mmsh":
		base := filepath.Base(strings.TrimRight(u.Path, "/"))
		if base == "" || base == "." || base == "/" {
			base = u.Hostname()
		}
		ext := strings.TrimPrefix(strings.ToLower(filepath.Ext(base)), ".")
		if ext == "" {
			ext = "flv"
			if scheme == "rtsp" || scheme == "rtsps" {
				ext = "mp4"
			}
		}
		return &model.VideoInfo{
			ID:        base,
			Title:     strings.TrimSuffix(base, filepath.Ext(base)),
			URL:       trimmed,
			Extractor: "commonprotocols:" + scheme,
			Formats: []model.Format{{
				ID:       scheme,
				URL:      trimmed,
				Ext:      ext,
				Protocol: scheme,
				HasVideo: true,
				HasAudio: true,
				Quality:  10000,
				Label:    strings.ToUpper(scheme) + " stream",
			}},
		}, true, nil
	}
	return nil, false, nil
}
