package utils

import "testing"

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
