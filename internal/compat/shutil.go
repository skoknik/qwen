// Кроссплатформенные файловые утилиты (1-to-1 аналог yt_dlp/compat/shutil.py).
package compat

import (
	"os/exec"
	"strings"
)

// Which ищет исполняемый файл в системном PATH (аналог shutil.which).
func Which(name string) string {
	p, err := exec.LookPath(strings.TrimSpace(name))
	if err != nil {
		return ""
	}
	return p
}
