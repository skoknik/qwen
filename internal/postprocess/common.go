// Общий интерфейс постобработчиков (1-to-1 аналог yt_dlp/postprocessor/common.py).
package postprocess

import (
	"context"
	"fmt"

	"github.com/godl/godl/internal/model"
)

// PostProcessor выполняет один шаг постобработки скачанного медиафайла.
// Возвращает обновлённый путь к файлу и список временных файлов на удаление.
type PostProcessor interface {
	Name() string
	Run(ctx context.Context, filePath string, info *model.VideoInfo) (newPath string, toDelete []string, err error)
}

// Pipeline последовательно запускает цепочку постобработчиков.
type Pipeline struct {
	Steps []PostProcessor
}

// NewPipeline создаёт конвейер постобработки.
func NewPipeline(steps ...PostProcessor) *Pipeline {
	return &Pipeline{Steps: steps}
}

// Add добавляет постобработчик в конец конвейера.
func (p *Pipeline) Add(step PostProcessor) {
	if step != nil {
		p.Steps = append(p.Steps, step)
	}
}

// Execute прогоняет filePath через все шаги конвейера.
func (p *Pipeline) Execute(ctx context.Context, filePath string, info *model.VideoInfo) (string, error) {
	cur := filePath
	for _, step := range p.Steps {
		next, _, err := step.Run(ctx, cur, info)
		if err != nil {
			return cur, fmt.Errorf("postprocessor %s: %w", step.Name(), err)
		}
		if next != "" {
			cur = next
		}
	}
	return cur, nil
}
