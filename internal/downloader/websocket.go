// Загрузчик бинарных медиапотоков через WebSocket (1-to-1 аналог yt_dlp/downloader/websocket.py).
package downloader

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"github.com/godl/godl/internal/networking"
)

// DownloadWebSocket подключается к ws:// или wss:// потоку и записывает бинарные фреймы в dest.
func (d *Downloader) DownloadWebSocket(ctx context.Context, wsURL, dest string, headers map[string]string, onProgress ProgressFn) (int64, error) {
	conn, err := networking.DialWebSocket(ctx, wsURL, headers)
	if err != nil {
		return 0, fmt.Errorf("websocket connect: %w", err)
	}
	defer conn.Close()

	if dir := filepath.Dir(dest); dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return 0, err
		}
	}
	f, err := os.Create(dest + ".part")
	if err != nil {
		return 0, err
	}

	var total int64
	for {
		if ctx.Err() != nil {
			break
		}
		opcode, payload, err := conn.ReadFrame()
		if err != nil {
			break
		}
		if opcode == networking.WSOpClose {
			break
		}
		if opcode == networking.WSOpPing {
			_ = conn.WriteFrame(networking.WSOpPong, payload)
			continue
		}
		if len(payload) > 0 {
			n, werr := f.Write(payload)
			total += int64(n)
			if werr != nil {
				f.Close()
				return total, werr
			}
			if onProgress != nil {
				onProgress(total, -1, 0)
			}
		}
	}
	if err := f.Close(); err != nil {
		return total, err
	}
	if err := os.Rename(dest+".part", dest); err != nil {
		return total, err
	}
	return total, nil
}
