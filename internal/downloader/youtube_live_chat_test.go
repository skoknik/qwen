package downloader

import "testing"

func TestParseLiveChatPage(t *testing.T) {
	raw := []byte(`{
		"continuationContents": {
			"liveChatContinuation": {
				"actions": [{
					"addChatItemAction": {
						"item": {
							"liveChatTextMessageRenderer": {
								"authorName": {"simpleText": "Gopher"},
								"timestampUsec": "1700000000000000",
								"message": {"runs": [{"text": "Hello "}, {"text": "world!"}]}
							}
						}
					}
				}],
				"continuations": [
					{"timedContinuationData": {"continuation": "NEXT_TOK_123"}}
				]
			}
		}
	}`)

	msgs, next, err := ParseLiveChatPage(raw)
	if err != nil {
		t.Fatalf("ParseLiveChatPage: %v", err)
	}
	if len(msgs) != 1 || msgs[0].Author != "Gopher" || msgs[0].Message != "Hello world!" {
		t.Fatalf("неожиданные сообщения: %+v", msgs)
	}
	if next != "NEXT_TOK_123" {
		t.Fatalf("nextContinuation = %q, want NEXT_TOK_123", next)
	}
}
