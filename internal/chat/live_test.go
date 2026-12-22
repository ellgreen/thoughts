package chat

import (
	"context"
	"os"
	"testing"
)

// Posts a real message to the channel behind the webhook:
//
//	THOUGHTS_CHAT_LIVE_TEST=https://hooks.slack.com/services/... go test -run Live ./internal/chat/
func TestLive(t *testing.T) {
	hook := os.Getenv("THOUGHTS_CHAT_LIVE_TEST")
	if hook == "" {
		t.Skip("set THOUGHTS_CHAT_LIVE_TEST to a Slack or Teams webhook to run")
	}
	if err := New(nil).Post(context.Background(), hook, hostile); err != nil {
		t.Fatal(err)
	}
	t.Log("look at the channel: nobody should have been mentioned, and only the last line should be a link")
}
