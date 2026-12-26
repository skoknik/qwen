// Загрузчик YouTube Live Chat в формате JSON Lines (.live_chat.json),
// 1-to-1 аналог yt_dlp/downloader/youtube_live_chat.py.
package downloader

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"

	"github.com/godl/godl/internal/utils"
)

// LiveChatMessage описывает одно сообщение чата трансляции/реплея YouTube.
type LiveChatMessage struct {
	TimestampUsec string `json:"timestamp_usec,omitempty"`
	OffsetMs      string `json:"video_offset_time_msec,omitempty"`
	Author        string `json:"author"`
	Message       string `json:"message"`
}

// ParseLiveChatPage извлекает действия чата и следующий continuation-токен из ответа /youtubei/v1/live_chat/get_live_chat.
func ParseLiveChatPage(data []byte) (messages []LiveChatMessage, nextContinuation string, err error) {
	var root map[string]any
	if err := json.Unmarshal(data, &root); err != nil {
		return nil, "", fmt.Errorf("разбор JSON live_chat: %w", err)
	}
	cont := utils.TraverseObj(root, "continuationContents", "liveChatContinuation")
	contMap, ok := cont.(map[string]any)
	if !ok {
		return nil, "", nil
	}

	if actions, ok := contMap["actions"].([]any); ok {
		for _, a := range actions {
			am, ok := a.(map[string]any)
			if !ok {
				continue
			}
			// Обычный live или replay action
			item := utils.TraverseObj(am, "addChatItemAction", "item", "liveChatTextMessageRenderer")
			offsetMs := ""
			if item == nil {
				offsetMs = utils.TraverseString(am, "replayChatItemAction", "videoOffsetTimeMsec")
				if subActions, ok := utils.TraverseObj(am, "replayChatItemAction", "actions").([]any); ok && len(subActions) > 0 {
					item = utils.TraverseObj(subActions[0], "addChatItemAction", "item", "liveChatTextMessageRenderer")
				}
			}
			rm, ok := item.(map[string]any)
			if !ok {
				continue
			}
			author := utils.TraverseString(rm, "authorName", "simpleText")
			ts := utils.TraverseString(rm, "timestampUsec")
			text := collectLiveChatRuns(rm["message"])
			if text != "" || author != "" {
				messages = append(messages, LiveChatMessage{
					TimestampUsec: ts,
					OffsetMs:      offsetMs,
					Author:        author,
					Message:       text,
				})
			}
		}
	}

	if conts, ok := contMap["continuations"].([]any); ok {
		for _, c := range conts {
			for _, key := range []string{"invalidationContinuationData", "timedContinuationData", "liveChatReplayContinuationData"} {
				if tok := utils.TraverseString(c, key, "continuation"); tok != "" {
					nextContinuation = tok
					break
				}
			}
			if nextContinuation != "" {
				break
			}
		}
	}
	return messages, nextContinuation, nil
}

// DownloadYouTubeLiveChat последовательно выгружает страницы чата по continuation-токену в JSONL-файл.
func (d *Downloader) DownloadYouTubeLiveChat(ctx context.Context, apiKey, initialContinuation, dest string, isReplay bool) (int64, error) {
	ep := "https://www.youtube.com/youtubei/v1/live_chat/get_live_chat?key=" + apiKey
	if isReplay {
		ep = "https://www.youtube.com/youtubei/v1/live_chat/get_live_chat_replay?key=" + apiKey
	}
	if dir := filepath.Dir(dest); dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return 0, err
		}
	}
	f, err := os.Create(dest)
	if err != nil {
		return 0, err
	}
	defer f.Close()

	cont := initialContinuation
	var written int64
	for cont != "" && ctx.Err() == nil {
		payload, _ := json.Marshal(map[string]any{
			"context": map[string]any{
				"client": map[string]any{"clientName": "WEB", "clientVersion": "2.20240726.00.00"},
			},
			"continuation": cont,
		})
		resp, err := d.Client.DoWithHeaders(http.MethodPost, ep, bytes.NewReader(payload), map[string]string{
			"Content-Type": "application/json",
		})
		if err != nil {
			return written, err
		}
		var body bytes.Buffer
		_, _ = body.ReadFrom(resp.Body)
		resp.Body.Close()
		if resp.StatusCode >= 400 {
			return written, fmt.Errorf("live_chat HTTP %d", resp.StatusCode)
		}
		msgs, next, err := ParseLiveChatPage(body.Bytes())
		if err != nil {
			return written, err
		}
		for _, m := range msgs {
			line, _ := json.Marshal(m)
			n, _ := f.Write(append(line, '\n'))
			written += int64(n)
		}
		if next == cont {
			break
		}
		cont = next
	}
	return written, nil
}

func collectLiveChatRuns(v any) string {
	m, ok := v.(map[string]any)
	if !ok {
		return ""
	}
	runs, ok := m["runs"].([]any)
	if !ok {
		return ""
	}
	var buf bytes.Buffer
	for _, r := range runs {
		if rm, ok := r.(map[string]any); ok {
			if t, ok := rm["text"].(string); ok {
				buf.WriteString(t)
			}
		}
	}
	return buf.String()
}
