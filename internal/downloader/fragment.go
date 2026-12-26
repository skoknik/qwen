// Фрагментный загрузчик с пулом воркеров и AES-128 расшифровкой
// (1-to-1 аналог yt_dlp/downloader/fragment.py).
package downloader

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"time"

	"github.com/godl/godl/internal/aes"
)

// Fragment описывает один сегмент потока (HLS/DASH).
type Fragment struct {
	URL      string
	Index    int
	ByteFrom int64 // для byte-range сегментов (если ByteTo > ByteFrom)
	ByteTo   int64
	Key      []byte // AES-128 ключ (опционально)
	IV       []byte // 16-байтный IV; если nil и Key задан — берётся SequenceIV(MediaSeq)
	MediaSeq uint64
}

// DownloadFragments параллельно скачивает фрагменты, при необходимости расшифровывает
// AES-128-CBC и атомарно записывает результат в dest через .part-файл.
func (d *Downloader) DownloadFragments(
	ctx context.Context,
	frags []Fragment,
	dest string,
	headers map[string]string,
	onProgress ProgressFn,
) (int64, error) {
	if len(frags) == 0 {
		return 0, fmt.Errorf("пустой список фрагментов")
	}

	workers := d.ConcurrentFragments
	if workers < 1 {
		workers = 1
	}
	if workers > len(frags) {
		workers = len(frags)
	}

	chunks := make([][]byte, len(frags))
	jobs := make(chan int, len(frags))
	for i := range frags {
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
		totalSegs   = int64(len(frags))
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
				frag := frags[idx]
				reqHeaders := make(map[string]string, len(headers)+1)
				for k, v := range headers {
					reqHeaders[k] = v
				}
				if frag.ByteTo > frag.ByteFrom {
					reqHeaders["Range"] = fmt.Sprintf("bytes=%d-%d", frag.ByteFrom, frag.ByteTo)
				}

				data, err := d.Client.GetContext(workerCtx, frag.URL, reqHeaders)
				if err != nil {
					errOnce.Do(func() {
						firstErr = fmt.Errorf("фрагмент %d/%d: %w", idx+1, len(frags), err)
						cancel()
					})
					return
				}

				if len(frag.Key) > 0 {
					iv := frag.IV
					if len(iv) == 0 {
						iv = aes.SequenceIV(frag.MediaSeq)
					}
					dec, derr := aes.DecryptCBC(data, frag.Key, iv)
					if derr != nil {
						errOnce.Do(func() {
							firstErr = fmt.Errorf("расшифровка фрагмента %d/%d: %w", idx+1, len(frags), derr)
							cancel()
						})
						return
					}
					data = dec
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
