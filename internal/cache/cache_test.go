package cache

import "testing"

func TestCacheStoreLoadRemove(t *testing.T) {
	c := New(t.TempDir())
	type item struct {
		Token string `json:"token"`
	}
	if err := c.Store("youtube-sig", "player_v1", item{Token: "abc"}); err != nil {
		t.Fatal(err)
	}
	var got item
	ok, err := c.Load("youtube-sig", "player_v1", &got)
	if err != nil || !ok || got.Token != "abc" {
		t.Fatalf("Load = (%v, %v, %+v)", ok, err, got)
	}
	if err := c.Remove(); err != nil {
		t.Fatal(err)
	}
	ok2, err := c.Load("youtube-sig", "player_v1", &got)
	if err != nil || ok2 {
		t.Fatalf("expected empty after Remove, got ok=%v err=%v", ok2, err)
	}
}
