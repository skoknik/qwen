// Package pot — 1-to-1 реализация YouTube PO Token Provider Framework
// (аналог yt_dlp/extractor/youtube/pot/{provider,cache,utils}.py).
package pot

import (
	"slices"
	"strings"
)

// WebPOClients — список Innertube-клиентов YouTube, использующих WebPO-токены
// (аналог yt_dlp.extractor.youtube.pot.utils.WEBPO_CLIENTS).
var WebPOClients = []string{
	"WEB",
	"MWEB",
	"TVHTML5",
	"TVHTML5_SIMPLY_EMBEDDED_PLAYER",
	"WEB_EMBEDDED_PLAYER",
	"WEB_CREATOR",
	"WEB_REMIX",
	"WEB_SAFARI",
}

// IsWebPOClient проверяет, относится ли Innertube clientName к семейству WebPO.
func IsWebPOClient(clientName string) bool {
	return slices.Contains(WebPOClients, strings.ToUpper(strings.TrimSpace(clientName)))
}

// GetWebPoContentBinding возвращает строку content_binding для WebPO-запроса
// согласно спецификации yt_dlp.extractor.youtube.pot.utils.get_webpo_content_binding:
//   - для контекста GVS: dataSyncId (при авторизации) или visitorData;
//   - для контекстов Player / Subs: videoID (с fallback на visitorData).
func GetWebPoContentBinding(req Request) (binding string, bindingType string) {
	switch req.Context {
	case ContextGVS:
		if req.IsAuthenticated && req.DataSyncID != "" {
			return req.DataSyncID, "datasync_id"
		}
		if req.VisitorData != "" {
			return req.VisitorData, "visitor_data"
		}
		if req.VideoID != "" {
			return req.VideoID, "video_id"
		}
	case ContextPlayer, ContextSubs:
		if req.VideoID != "" {
			return req.VideoID, "video_id"
		}
		if req.VisitorData != "" {
			return req.VisitorData, "visitor_data"
		}
	default:
		if req.VideoID != "" {
			return req.VideoID, "video_id"
		}
		if req.VisitorData != "" {
			return req.VisitorData, "visitor_data"
		}
	}
	return "", ""
}

// TraverseMap безопасно извлекает вложенное строковое значение из map[string]any.
func TraverseMap(root map[string]any, path ...string) string {
	var cur any = root
	for _, key := range path {
		m, ok := cur.(map[string]any)
		if !ok || m == nil {
			return ""
		}
		cur, ok = m[key]
		if !ok {
			return ""
		}
	}
	if s, ok := cur.(string); ok {
		return s
	}
	return ""
}
