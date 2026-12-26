// 1-to-1 реализация yt_dlp/compat/_legacy.py: CompatSetenv.
package compat

import "os"

// CompatSetenv устанавливает переменную окружения key=value (аналог compat_setenv).
func CompatSetenv(key, value string) error {
	return os.Setenv(key, value)
}
