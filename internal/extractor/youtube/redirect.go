// 1-to-1 реализация yt_dlp/extractor/youtube/_redirect.py:
// YoutubeYtBeIE, YoutubeLivestreamEmbedIE, YoutubeYtUserIE, YoutubeFavouritesIE,
// YoutubeFeedsInfoExtractor, YoutubeWatchLaterIE, YoutubeRecommendedIE,
// YoutubeSubscriptionsIE, YoutubeHistoryIE, YoutubeShortsAudioPivotIE, YoutubeConsentRedirectIE.
package youtube

import (
	"fmt"
	"net/url"
	"regexp"
	"strings"
)

var (
	reYtBe             = regexp.MustCompile(`(?i)^https?://(?:www\.)?youtu\.be/([0-9A-Za-z_-]{11})`)
	reLivestreamEmbed  = regexp.MustCompile(`(?i)^https?://(?:www\.)?youtube(?:-nocookie)?\.com/embed/live_stream\?.*channel=([0-9A-Za-z_-]+)`)
	reYtUser           = regexp.MustCompile(`(?i)^ytuser:(.+)$`)
	reShortsAudioPivot = regexp.MustCompile(`(?i)^https?://(?:www\.)?youtube\.com/source/([0-9A-Za-z_-]{11})/shorts`)
	reConsentRedirect  = regexp.MustCompile(`(?i)^https?://consent\.youtube\.com/m\?`)
)

// YoutubeYtBeIE разрешает короткие ссылки youtu.be/<id> в канонический URL.
type YoutubeYtBeIE struct{}

func (*YoutubeYtBeIE) Name() string { return "youtube:youtu_be" }
func (*YoutubeYtBeIE) ResolveURL(raw string) (string, bool) {
	m := reYtBe.FindStringSubmatch(raw)
	if len(m) < 2 {
		return "", false
	}
	return "https://www.youtube.com/watch?v=" + m[1], true
}

// YoutubeLivestreamEmbedIE разрешает /embed/live_stream?channel=<id> в URL трансляции канала.
type YoutubeLivestreamEmbedIE struct{}

func (*YoutubeLivestreamEmbedIE) Name() string { return "youtube:livestream_embed" }
func (*YoutubeLivestreamEmbedIE) ResolveURL(raw string) (string, bool) {
	m := reLivestreamEmbed.FindStringSubmatch(raw)
	if len(m) < 2 {
		return "", false
	}
	return fmt.Sprintf("https://www.youtube.com/channel/%s/live", m[1]), true
}

// YoutubeYtUserIE разрешает префикс ytuser:<username> в URL канала YouTube.
type YoutubeYtUserIE struct{}

func (*YoutubeYtUserIE) Name() string { return "youtube:user" }
func (*YoutubeYtUserIE) ResolveURL(raw string) (string, bool) {
	m := reYtUser.FindStringSubmatch(strings.TrimSpace(raw))
	if len(m) < 2 {
		return "", false
	}
	return "https://www.youtube.com/user/" + strings.TrimSpace(m[1]), true
}

// YoutubeFeedsInfoExtractor — базовый тип для служебных лент (:ytfav, :ytwatchlater, :ytrec, :ytsubs, :ythistory).
type YoutubeFeedsInfoExtractor struct {
	IEName    string
	Prefix    string
	TargetURL string
}

func (f YoutubeFeedsInfoExtractor) Name() string { return f.IEName }
func (f YoutubeFeedsInfoExtractor) ResolveURL(raw string) (string, bool) {
	if strings.EqualFold(strings.TrimSpace(raw), f.Prefix) {
		return f.TargetURL, true
	}
	return "", false
}

// Предопределённые экземпляры лент YouTube (1-to-1 с _redirect.py).
var (
	YoutubeFavouritesIE    = YoutubeFeedsInfoExtractor{IEName: "youtube:favorites", Prefix: ":ytfav", TargetURL: "https://www.youtube.com/playlist?list=LL"}
	YoutubeWatchLaterIE    = YoutubeFeedsInfoExtractor{IEName: "youtube:watchlater", Prefix: ":ytwatchlater", TargetURL: "https://www.youtube.com/playlist?list=WL"}
	YoutubeRecommendedIE   = YoutubeFeedsInfoExtractor{IEName: "youtube:recommended", Prefix: ":ytrec", TargetURL: "https://www.youtube.com/feed/recommended"}
	YoutubeSubscriptionsIE = YoutubeFeedsInfoExtractor{IEName: "youtube:subscriptions", Prefix: ":ytsubs", TargetURL: "https://www.youtube.com/feed/subscriptions"}
	YoutubeHistoryIE       = YoutubeFeedsInfoExtractor{IEName: "youtube:history", Prefix: ":ythistory", TargetURL: "https://www.youtube.com/feed/history"}
)

// YoutubeShortsAudioPivotIE разрешает /source/<id>/shorts в ссылку на оригинальное видео.
type YoutubeShortsAudioPivotIE struct{}

func (*YoutubeShortsAudioPivotIE) Name() string { return "youtube:shorts:pivot:audio" }
func (*YoutubeShortsAudioPivotIE) ResolveURL(raw string) (string, bool) {
	m := reShortsAudioPivot.FindStringSubmatch(raw)
	if len(m) < 2 {
		return "", false
	}
	return "https://www.youtube.com/watch?v=" + m[1], true
}

// YoutubeConsentRedirectIE извлекает параметр continue= из страницы согласия consent.youtube.com.
type YoutubeConsentRedirectIE struct{}

func (*YoutubeConsentRedirectIE) Name() string { return "youtube:consent" }
func (*YoutubeConsentRedirectIE) ResolveURL(raw string) (string, bool) {
	if !reConsentRedirect.MatchString(raw) {
		return "", false
	}
	u, err := url.Parse(raw)
	if err != nil {
		return "", false
	}
	cont := u.Query().Get("continue")
	if cont == "" {
		return "", false
	}
	return cont, true
}
