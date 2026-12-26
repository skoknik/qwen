// Выполнение пользовательской команды после скачивания (--exec),
// 1-to-1 аналог yt_dlp/postprocessor/exec.py.
package postprocess

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"

	"github.com/godl/godl/internal/model"
)

// ExecPP запускает shell-команду для каждого скачанного файла.
type ExecPP struct {
	Command string
}

// NewExecPP создаёт ExecPP с шаблоном команды (поддерживаются {} и %(filepath)q).
func NewExecPP(cmd string) *ExecPP {
	return &ExecPP{Command: strings.TrimSpace(cmd)}
}

// Name возвращает имя постобработчика.
func (e *ExecPP) Name() string { return "Exec" }

// ExpandCommand подставляет экранированный путь к файлу в шаблон команды.
func (e *ExecPP) ExpandCommand(filePath string) string {
	quoted := shellQuote(filePath)
	cmd := e.Command
	if strings.Contains(cmd, "{}") {
		cmd = strings.ReplaceAll(cmd, "{}", quoted)
	} else if strings.Contains(cmd, "%(filepath)q") {
		cmd = strings.ReplaceAll(cmd, "%(filepath)q", quoted)
	} else if strings.Contains(cmd, "%(filepath)s") {
		cmd = strings.ReplaceAll(cmd, "%(filepath)s", filePath)
	} else {
		cmd = cmd + " " + quoted
	}
	return cmd
}

// Run выполняет команду через системную оболочку (sh -c / cmd /C).
func (e *ExecPP) Run(ctx context.Context, filePath string, _ *model.VideoInfo) (string, []string, error) {
	if e.Command == "" {
		return filePath, nil, nil
	}
	full := e.ExpandCommand(filePath)
	var cmd *exec.Cmd
	if runtime.GOOS == "windows" {
		cmd = exec.CommandContext(ctx, "cmd", "/C", full)
	} else {
		cmd = exec.CommandContext(ctx, "sh", "-c", full)
	}
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return filePath, nil, fmt.Errorf("exec %q: %w", full, err)
	}
	return filePath, nil, nil
}

func shellQuote(s string) string {
	if runtime.GOOS == "windows" {
		return `"` + strings.ReplaceAll(s, `"`, `\"`) + `"`
	}
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}
