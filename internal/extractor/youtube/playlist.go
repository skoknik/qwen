package youtube

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"github.com/godl/godl/internal/extractor"
	"github.com/godl/godl/internal/extractor/youtube/innertube"
	"github.com/godl/godl/internal/model"
	"github.com/godl/godl/internal/utils"
)

// playlistBrowseResponse — минимальное представление ответа /youtubei/v1/browse
// для плейлистов YouTube (VL<playlist_id>) с поддержкой continuation-пагинации.
type playlistEntryStub struct {
	VideoID  string
	Title    string
	Uploader string
	Duration float64
}

// ExtractPlaylist извлекает метаданные и элементы плейлиста через InnerTube Browse API
// с поддержкой пагинации и фильтра --playlist-items.
func (e *Extractor) ExtractPlaylist(ctx context.Context, playlistID string, opts *extractor.Options) (*model.VideoInfo, error) {
	fetcher := innertubeFetcher{c: opts.Client}
	browseID := playlistID
	if !strings.HasPrefix(browseID, "VL") {
		browseID = "VL" + playlistID
	}

	var (
		title        string
		allStubs     []playlistEntryStub
		continuation string
	)

	// До 25 страниц пагинации (до ~2500 видео), чтобы избежать бесконечного цикла.
	for page := 0; page < 25; page++ {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		raw, err := innertube.Browse(fetcher, browseID, continuation, innertube.Web)
		if err != nil {
			if page == 0 {
				return nil, fmt.Errorf("загрузка плейлиста %s: %w", playlistID, err)
			}
			break
		}
		pageTitle, stubs, nextToken, err := ParsePlaylistBrowse(raw)
		if err != nil {
			return nil, err
		}
		if title == "" && pageTitle != "" {
			title = pageTitle
		}
		allStubs = append(allStubs, stubs...)
		if nextToken == "" || nextToken == continuation {
			break
		}
		continuation = nextToken
	}

	if title == "" {
		title = "YouTube Playlist " + playlistID
	}
	indices, err := utils.ParsePlaylistItems(opts.PlaylistItems, len(allStubs))
	if err != nil {
		return nil, err
	}

	entries := make([]*model.VideoInfo, 0, len(indices))
	for _, idx := range indices {
		st := allStubs[idx]
		entries = append(entries, &model.VideoInfo{
			ID:            st.VideoID,
			Title:         st.Title,
			URL:           "https://www.youtube.com/watch?v=" + st.VideoID,
			WebpageURL:    "https://www.youtube.com/watch?v=" + st.VideoID,
			Extractor:     "youtube",
			Uploader:      st.Uploader,
			Duration:      st.Duration,
			Playlist:      title,
			PlaylistID:    playlistID,
			PlaylistIndex: idx + 1,
			PlaylistCount: len(allStubs),
		})
	}

	return &model.VideoInfo{
		ID:            playlistID,
		Title:         title,
		Playlist:      title,
		PlaylistID:    playlistID,
		PlaylistCount: len(allStubs),
		URL:           "https://www.youtube.com/playlist?list=" + playlistID,
		WebpageURL:    "https://www.youtube.com/playlist?list=" + playlistID,
		Extractor:     "youtube:playlist",
		Entries:       entries,
	}, nil
}

// ParsePlaylistBrowse рекурсивно извлекает title, элементы playlistVideoRenderer
// и токен продолжения continuationCommand.token из JSON ответа InnerTube browse.
func ParsePlaylistBrowse(data []byte) (title string, items []playlistEntryStub, nextToken string, err error) {
	var root any
	if err := json.Unmarshal(data, &root); err != nil {
		return "", nil, "", fmt.Errorf("разбор JSON плейлиста: %w", err)
	}
	seen := map[string]bool{}
	var walk func(node any)
	walk = func(node any) {
		switch v := node.(type) {
		case map[string]any:
			if title == "" {
				if hdr, ok := v["playlistHeaderRenderer"].(map[string]any); ok {
					title = readYTText(hdr["title"])
				}
				if meta, ok := v["playlistMetadataRenderer"].(map[string]any); ok {
					if s, ok := meta["title"].(string); ok && s != "" {
						title = s
					}
				}
			}
			if pvr, ok := v["playlistVideoRenderer"].(map[string]any); ok {
				vid, _ := pvr["videoId"].(string)
				if vid != "" && !seen[vid] {
					seen[vid] = true
					durSec, _ := strconv.ParseFloat(stringVal(pvr["lengthSeconds"]), 64)
					items = append(items, playlistEntryStub{
						VideoID:  vid,
						Title:    readYTText(pvr["title"]),
						Uploader: readYTText(pvr["shortBylineText"]),
						Duration: durSec,
					})
				}
			}
			if nextToken == "" {
				if cc, ok := v["continuationCommand"].(map[string]any); ok {
					if tok, ok := cc["token"].(string); ok && tok != "" {
						nextToken = tok
					}
				}
			}
			for _, child := range v {
				walk(child)
			}
		case []any:
			for _, elem := range v {
				walk(elem)
			}
		}
	}
	walk(root)
	return title, items, nextToken, nil
}

func readYTText(node any) string {
	m, ok := node.(map[string]any)
	if !ok {
		return ""
	}
	if s, ok := m["simpleText"].(string); ok {
		return s
	}
	if runs, ok := m["runs"].([]any); ok {
		var sb strings.Builder
		for _, r := range runs {
			if rm, ok := r.(map[string]any); ok {
				if t, ok := rm["text"].(string); ok {
					sb.WriteString(t)
				}
			}
		}
		return sb.String()
	}
	return ""
}

func stringVal(v any) string {
	if s, ok := v.(string); ok {
		return s
	}
	return ""
}
