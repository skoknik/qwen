// Вкладки каналов YouTube (/@handle/videos, /channel/UC...),
// 1-to-1 аналог yt_dlp/extractor/youtube/_tab.py.
package youtube

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"regexp"
	"strings"

	"github.com/godl/godl/internal/extractor"
	"github.com/godl/godl/internal/extractor/youtube/innertube"
	"github.com/godl/godl/internal/model"
	"github.com/godl/godl/internal/utils"
)

var (
	reChannelID     = regexp.MustCompile(`^/channel/(UC[A-Za-z0-9_-]{20,})`)
	reChannelHandle = regexp.MustCompile(`^/(@[^/]+|c/[^/]+|user/[^/]+)`)
)

// IsTabURL проверяет, является ли URL страницей канала/вкладки YouTube.
func IsTabURL(u *url.URL) bool {
	return reChannelID.MatchString(u.Path) || reChannelHandle.MatchString(u.Path)
}

// ExtractTab извлекает список видео канала YouTube (/channel/UC... или /@handle).
func (e *Extractor) ExtractTab(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	if opts == nil {
		opts = &extractor.Options{Client: utils.NewClient()}
	}
	var browseID string
	if m := reChannelID.FindStringSubmatch(u.Path); m != nil {
		browseID = m[1]
	}

	// Если передан /@handle, загружаем HTML-страницу канала и извлекаем ytInitialData.
	if browseID == "" {
		htmlBytes, err := opts.Client.GetContext(ctx, u.String(), map[string]string{
			"Cookie": "CONSENT=YES+1",
		})
		if err != nil {
			return nil, fmt.Errorf("загрузка страницы канала YouTube: %w", err)
		}
		initData, err := utils.ExtractJSONObject(string(htmlBytes), "ytInitialData")
		if err != nil {
			return nil, fmt.Errorf("ytInitialData не найден на странице канала: %w", err)
		}
		return parseChannelTabData(initData, u.String())
	}

	data, err := innertube.Browse(innertubeFetcher{opts.Client}, browseID, "", innertube.Web)
	if err != nil {
		return nil, fmt.Errorf("browse канала %s: %w", browseID, err)
	}
	return parseChannelTabData(data, u.String())
}

func parseChannelTabData(data []byte, pageURL string) (*model.VideoInfo, error) {
	var root map[string]any
	if err := json.Unmarshal(data, &root); err != nil {
		return nil, err
	}
	title := utils.TraverseString(root, "metadata", "channelMetadataRenderer", "title")
	chID := utils.TraverseString(root, "metadata", "channelMetadataRenderer", "externalId")
	if title == "" {
		title = strings.Trim(pageURL, "/")
	}

	entries := ParseSearchResults(data, 0)
	if len(entries) == 0 {
		return nil, fmt.Errorf("видео на вкладке канала не найдены")
	}
	return &model.VideoInfo{
		ID:            chID,
		Title:         title,
		Uploader:      title,
		Playlist:      title,
		PlaylistID:    chID,
		PlaylistCount: len(entries),
		URL:           pageURL,
		WebpageURL:    pageURL,
		Extractor:     "youtube:tab",
		Entries:       entries,
	}, nil
}
