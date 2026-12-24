package cli

import (
	"testing"

	"github.com/godl/godl/internal/model"
)

func TestPickFormat(t *testing.T) {
	info := &model.VideoInfo{Formats: []model.Format{
		{ID: "18", Quality: 10755, HasVideo: true},
		{ID: "248", Quality: 11003, HasVideo: true},
		{ID: "251", Quality: 9100, HasAudio: true},
	}}
	if f, err := pickFormat(info, "best"); err != nil || f.ID != "248" {
		t.Errorf("best = %v, %v", f, err)
	}
	if f, err := pickFormat(info, "worst"); err != nil || f.ID != "251" {
		t.Errorf("worst = %v, %v", f, err)
	}
	if f, err := pickFormat(info, "18"); err != nil || f.ID != "18" {
		t.Errorf("by id = %v, %v", f, err)
	}
	if _, err := pickFormat(info, "999"); err == nil {
		t.Error("ожидалась ошибка для несуществующего формата")
	}
}

func TestRenderOutput(t *testing.T) {
	o := &options{}
	info := &model.VideoInfo{Title: "Привет/Мир: тест", ID: "abc123"}
	f := &model.Format{Ext: "mp4"}
	got := renderOutput(o, info, f)
	if got != "Привет_Мир_ тест [abc123].mp4" {
		t.Errorf("renderOutput = %q", got)
	}
	o.Output = "custom.%(ext)s"
	if got := renderOutput(o, info, f); got != "custom.mp4" {
		t.Errorf("renderOutput custom = %q", got)
	}
}
