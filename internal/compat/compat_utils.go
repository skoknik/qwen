// 1-to-1 реализация yt_dlp/compat/compat_utils.py:
// EnhancedModule, GetPackageInfo, PassthroughModule.
package compat

import "strings"

// PackageInfo описывает имя пакета и родительского пространства имён (аналог get_package_info).
type PackageInfo struct {
	Name    string
	Package string
	IsPkg   bool
}

// EnhancedModule хранит таблицу проброшенных символов модуля (аналог class EnhancedModule).
type EnhancedModule struct {
	Name    string
	Exports map[string]any
}

// GetPackageInfo разбирает полное имя модуля в стиле Python ("yt_dlp.compat.imghdr").
func GetPackageInfo(moduleName string) PackageInfo {
	parts := strings.Split(moduleName, ".")
	if len(parts) <= 1 {
		return PackageInfo{Name: moduleName, Package: "", IsPkg: true}
	}
	return PackageInfo{
		Name:    parts[len(parts)-1],
		Package: strings.Join(parts[:len(parts)-1], "."),
		IsPkg:   false,
	}
}

// PassthroughModule создаёт EnhancedModule с пробросом символов (аналог passthrough_module).
func PassthroughModule(name string, exports map[string]any) *EnhancedModule {
	cp := make(map[string]any, len(exports))
	for k, v := range exports {
		cp[k] = v
	}
	return &EnhancedModule{Name: name, Exports: cp}
}
