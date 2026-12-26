package youtube

import (
	"github.com/godl/godl/internal/model"
	"github.com/godl/godl/internal/selector"
)

// Selection — алиас на selector.Selection для обратной совместимости.
type Selection = selector.Selection

// ParseFormatSelector делегирует разбор селектора в пакет internal/selector.
func ParseFormatSelector(sel string) ([]selector.Chain, error) {
	return selector.Parse(sel)
}

// PickFormat делегирует выбор форматов в пакет internal/selector.
func PickFormat(info *model.VideoInfo, sel string) (*Selection, error) {
	return selector.Pick(info, sel)
}
