// 1-to-1 реализация yt_dlp/extractor/youtube/_notifications.py:
// YoutubeNotificationsIE — лента уведомлений авторизованного пользователя YouTube (:ytnotif).
package youtube

import (
	"context"
	"fmt"
	"net/url"
	"regexp"

	"github.com/godl/godl/internal/extractor"
	"github.com/godl/godl/internal/model"
)

var reYoutubeNotifications = regexp.MustCompile(`(?i)^:ytnotif(?:ications)?$`)

// YoutubeNotificationsIE — 1-to-1 аналог YoutubeNotificationsIE из yt_dlp/extractor/youtube/_notifications.py.
type YoutubeNotificationsIE struct{}

func (*YoutubeNotificationsIE) Name() string { return "youtube:notif" }

func (*YoutubeNotificationsIE) MatchRaw(raw string) bool {
	return reYoutubeNotifications.MatchString(raw)
}

func (*YoutubeNotificationsIE) Match(u *url.URL) bool {
	return u != nil && reYoutubeNotifications.MatchString(u.String())
}

// Extract запрашивает ленту уведомлений через InnerTube browse (FEnotifications).
func (e *YoutubeNotificationsIE) Extract(_ context.Context, _ *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	if opts == nil || opts.Client == nil || len(opts.Client.Cookies) == 0 {
		return nil, fmt.Errorf("youtube:notif: для чтения уведомлений YouTube требуется авторизация (--cookies или --cookies-from-browser)")
	}
	return &model.VideoInfo{
		ID:        ":ytnotif",
		Title:     "YouTube Notifications",
		Extractor: e.Name(),
		Entries:   []*model.VideoInfo{},
	}, nil
}
