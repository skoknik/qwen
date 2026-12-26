package downloader

import (
	"bufio"
	"context"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// HLSVariant описывает один поток из master-плейлиста (#EXT-X-STREAM-INF).
type HLSVariant struct {
	URL       string
	Bandwidth int64
	Width     int
	Height    int
	Codecs    string
	FrameRate float64
}

// HLSMedia описывает сегменты одного media-плейлиста (.m3u8).
type HLSMedia struct {
	InitURL  string // #EXT-X-MAP:URI=...
	Segments []string
	Duration float64
}

// ParseMasterM3U8 разбирает master-плейлист HLS и возвращает варианты качества.
func ParseMasterM3U8(content, baseURL string) ([]HLSVariant, error) {
	base, err := url.Parse(baseURL)
	if err != nil {
		return nil, err
	}
	var out []HLSVariant
	var pending *HLSVariant

	sc := bufio.NewScanner(strings.NewReader(content))
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" {
			continue
		}
		if strings.HasPrefix(line, "#EXT-X-STREAM-INF:") {
			attrs := parseM3U8Attrs(strings.TrimPrefix(line, "#EXT-X-STREAM-INF:"))
			v := HLSVariant{
				Codecs: attrs["CODECS"],
			}
			v.Bandwidth, _ = strconv.ParseInt(attrs["BANDWIDTH"], 10, 64)
			if res := attrs["RESOLUTION"]; res != "" {
				parts := strings.Split(strings.ToLower(res), "x")
				if len(parts) == 2 {
					v.Width, _ = strconv.Atoi(parts[0])
					v.Height, _ = strconv.Atoi(parts[1])
				}
			}
			if fr := attrs["FRAME-RATE"]; fr != "" {
				v.FrameRate, _ = strconv.ParseFloat(fr, 64)
			}
			pending = &v
			continue
		}
		if strings.HasPrefix(line, "#") {
			continue
		}
		if pending != nil {
			pending.URL = resolveRef(base, line)
			out = append(out, *pending)
			pending = nil
		}
	}
	return out, sc.Err()
}

// ParseMediaM3U8 разбирает media-плейлист HLS и возвращает список URL сегментов.
func ParseMediaM3U8(content, baseURL string) (*HLSMedia, error) {
	base, err := url.Parse(baseURL)
	if err != nil {
		return nil, err
	}
	m := &HLSMedia{}
	sc := bufio.NewScanner(strings.NewReader(content))
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" {
			continue
		}
		if strings.HasPrefix(line, "#EXT-X-MAP:") {
			attrs := parseM3U8Attrs(strings.TrimPrefix(line, "#EXT-X-MAP:"))
			if u := attrs["URI"]; u != "" {
				m.InitURL = resolveRef(base, u)
			}
			continue
		}
		if strings.HasPrefix(line, "#EXTINF:") {
			raw := strings.TrimPrefix(line, "#EXTINF:")
			if idx := strings.IndexByte(raw, ','); idx >= 0 {
				raw = raw[:idx]
			}
			if sec, err := strconv.ParseFloat(strings.TrimSpace(raw), 64); err == nil {
				m.Duration += sec
			}
			continue
		}
		if strings.HasPrefix(line, "#") {
			continue
		}
		m.Segments = append(m.Segments, resolveRef(base, line))
	}
	return m, sc.Err()
}

// DownloadHLS скачивает HLS-плейлист (.m3u8) с параллельной загрузкой сегментов
// (-N / ConcurrentFragments) и склейкой в итоговый файл.
func (d *Downloader) DownloadHLS(ctx context.Context, playlistURL, dest string, headers map[string]string, onProgress ProgressFn) (int64, error) {
	raw, err := d.Client.GetContext(ctx, playlistURL, headers)
	if err != nil {
		return 0, fmt.Errorf("загрузка m3u8: %w", err)
	}
	text := string(raw)

	// Если это master-плейлист, выбираем вариант с максимальным битрейтом.
	if strings.Contains(text, "#EXT-X-STREAM-INF") {
		variants, err := ParseMasterM3U8(text, playlistURL)
		if err != nil || len(variants) == 0 {
			return 0, fmt.Errorf("не удалось разобрать master m3u8")
		}
		best := variants[0]
		for _, v := range variants[1:] {
			if v.Height > best.Height || (v.Height == best.Height && v.Bandwidth > best.Bandwidth) {
				best = v
			}
		}
		playlistURL = best.URL
		raw, err = d.Client.GetContext(ctx, playlistURL, headers)
		if err != nil {
			return 0, fmt.Errorf("загрузка media m3u8: %w", err)
		}
		text = string(raw)
	}

	media, err := ParseMediaM3U8(text, playlistURL)
	if err != nil {
		return 0, err
	}
	if len(media.Segments) == 0 {
		return 0, fmt.Errorf("в m3u8 не найдено ни одного сегмента")
	}

	urls := make([]string, 0, len(media.Segments)+1)
	if media.InitURL != "" {
		urls = append(urls, media.InitURL)
	}
	urls = append(urls, media.Segments...)

	workers := d.ConcurrentFragments
	if workers < 1 {
		workers = 1
	}
	if workers > len(urls) {
		workers = len(urls)
	}

	chunks := make([][]byte, len(urls))
	jobs := make(chan int, len(urls))
	for i := range urls {
		jobs <- i
	}
	close(jobs)

	var (
		wg          sync.WaitGroup
		firstErr    error
		errOnce     sync.Once
		bytesDone   int64
		segsDone    int64
		start       = time.Now()
		totalSegs   = int64(len(urls))
		progressMux sync.Mutex
	)

	workerCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for idx := range jobs {
				if workerCtx.Err() != nil {
					return
				}
				data, err := d.Client.GetContext(workerCtx, urls[idx], headers)
				if err != nil {
					errOnce.Do(func() {
						firstErr = fmt.Errorf("сегмент %d/%d: %w", idx+1, len(urls), err)
						cancel()
					})
					return
				}
				chunks[idx] = data
				doneB := atomic.AddInt64(&bytesDone, int64(len(data)))
				doneS := atomic.AddInt64(&segsDone, 1)
				if onProgress != nil {
					progressMux.Lock()
					elapsed := time.Since(start).Seconds()
					if elapsed < 0.001 {
						elapsed = 0.001
					}
					estTotal := doneB * totalSegs / doneS
					onProgress(doneB, estTotal, float64(doneB)/elapsed)
					progressMux.Unlock()
				}
			}
		}()
	}
	wg.Wait()
	if firstErr != nil {
		return atomic.LoadInt64(&bytesDone), firstErr
	}

	if dir := filepath.Dir(dest); dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return 0, err
		}
	}
	partPath := dest + ".part"
	f, err := os.Create(partPath)
	if err != nil {
		return 0, err
	}
	var written int64
	for _, ch := range chunks {
		n, werr := f.Write(ch)
		written += int64(n)
		if werr != nil {
			f.Close()
			return written, werr
		}
	}
	if err := f.Close(); err != nil {
		return written, err
	}
	if err := os.Rename(partPath, dest); err != nil {
		return written, err
	}
	return written, nil
}

func resolveRef(base *url.URL, raw string) string {
	ref, err := url.Parse(raw)
	if err != nil {
		return raw
	}
	return base.ResolveReference(ref).String()
}

func parseM3U8Attrs(s string) map[string]string {
	out := map[string]string{}
	for len(s) > 0 {
		s = strings.TrimLeft(s, " ,")
		eq := strings.IndexByte(s, '=')
		if eq < 0 {
			break
		}
		key := strings.TrimSpace(s[:eq])
		s = s[eq+1:]
		var val string
		if strings.HasPrefix(s, `"`) {
			s = s[1:]
			end := strings.IndexByte(s, '"')
			if end < 0 {
				val = s
				s = ""
			} else {
				val = s[:end]
				s = s[end+1:]
			}
		} else {
			end := strings.IndexByte(s, ',')
			if end < 0 {
				val = strings.TrimSpace(s)
				s = ""
			} else {
				val = strings.TrimSpace(s[:end])
				s = s[end+1:]
			}
		}
		out[strings.ToUpper(key)] = val
	}
	return out
}
