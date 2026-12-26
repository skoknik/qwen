package utils

import (
	"reflect"
	"testing"
)

func TestExtractJSONObject(t *testing.T) {
	html := `var x = 1; ytInitialPlayerResponse = {"a": {"b": "c}{"}, "d": [1,2]}; var y = 2;`
	got, err := ExtractJSONObject(html, "ytInitialPlayerResponse")
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != `{"a": {"b": "c}{"}, "d": [1,2]}` {
		t.Fatalf("неверный объект: %s", got)
	}
}

func TestParseISODuration(t *testing.T) {
	cases := map[string]float64{
		"PT4M12S":  252,
		"PT1H2M3S": 3723,
		"PT45S":    45,
		"PT2H":     7200,
		"":         0,
	}
	for in, want := range cases {
		if got := ParseISODuration(in); got != want {
			t.Errorf("ParseISODuration(%q) = %v, want %v", in, got, want)
		}
	}
}

func TestParseByteSize(t *testing.T) {
	cases := map[string]int64{
		"500K":  500 * 1024,
		"2M":    2 * 1024 * 1024,
		"1.5M":  int64(1.5 * 1024 * 1024),
		"1024":  1024,
		"10MiB": 10 * 1024 * 1024,
	}
	for in, want := range cases {
		got, err := ParseByteSize(in)
		if err != nil || got != want {
			t.Errorf("ParseByteSize(%q) = %d (%v), want %d", in, got, err, want)
		}
	}
}

func TestParsePlaylistItems(t *testing.T) {
	got, err := ParsePlaylistItems("1,3:5,-1", 8)
	if err != nil {
		t.Fatal(err)
	}
	want := []int{0, 2, 3, 4, 7}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}

	step, err := ParsePlaylistItems("1:6:2", 10)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(step, []int{0, 2, 4}) {
		t.Fatalf("step got %v", step)
	}
}
