package youtube

import "testing"

func TestParsePlaylistBrowse(t *testing.T) {
	payload := `{
	  "metadata": {
	    "playlistMetadataRenderer": { "title": "Go Tutorials" }
	  },
	  "contents": {
	    "items": [
	      {
	        "playlistVideoRenderer": {
	          "videoId": "aaaaaaaaaaa",
	          "title": { "runs": [{"text": "Lesson 1"}] },
	          "shortBylineText": { "runs": [{"text": "Gopher"}] },
	          "lengthSeconds": "320"
	        }
	      },
	      {
	        "playlistVideoRenderer": {
	          "videoId": "bbbbbbbbbbb",
	          "title": { "simpleText": "Lesson 2" },
	          "lengthSeconds": "415"
	        }
	      },
	      {
	        "continuationItemRenderer": {
	          "continuationEndpoint": {
	            "continuationCommand": { "token": "NEXT_PAGE_TOKEN" }
	          }
	        }
	      }
	    ]
	  }
	}`

	title, items, token, err := ParsePlaylistBrowse([]byte(payload))
	if err != nil {
		t.Fatal(err)
	}
	if title != "Go Tutorials" {
		t.Errorf("title = %q", title)
	}
	if len(items) != 2 || items[0].VideoID != "aaaaaaaaaaa" || items[1].Title != "Lesson 2" {
		t.Fatalf("items = %+v", items)
	}
	if token != "NEXT_PAGE_TOKEN" {
		t.Errorf("token = %q", token)
	}
}
