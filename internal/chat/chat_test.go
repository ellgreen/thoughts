package chat

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/pressbed/thoughts/internal/config"
)

func TestKind(t *testing.T) {
	const teams = "https://default0a1b.c2.environment.api.powerplatform.com:443/powerautomate/automations/direct/workflows/abc/triggers/manual/paths/invoke?api-version=1&sig=x"
	extra := New([]config.ChatHost{{Kind: "slack", Host: "chat.example.com:8443"}, {Kind: "teams", Host: "*.logic.azure.us"}})
	tests := []struct {
		url  string
		want Kind
		err  error
	}{
		{"https://hooks.slack.com/services/T0/B0/xyz", Slack, nil},
		{"https://HOOKS.slack.com:443/services/T0/B0/xyz", Slack, nil},
		{teams, Teams, nil},
		{"https://prod-12.westus.logic.azure.com:443/workflows/abc/triggers/manual/paths/invoke?sig=x", Teams, nil},
		{"https://chat.example.com:8443/hooks/abc", Slack, nil},
		{"https://prod-1.usgovtexas.logic.azure.us/workflows/abc", Teams, nil},
		{"https://acme.webhook.office.com/webhookb2/abc", "", ErrConnector},

		{"http://hooks.slack.com/services/T0/B0/xyz", "", ErrNotAWebhook},
		{"https://hooks.slack.com:8080/services/T0/B0/xyz", "", ErrNotAWebhook},
		{"https://hooks.slack.com/", "", ErrNotAWebhook},
		{"https://hooks.slack.com.evil.example/services/T0", "", ErrNotAWebhook},
		{"https://hooks.slack.com@169.254.169.254/services/T0", "", ErrNotAWebhook},
		{"https://169.254.169.254/services/T0?h=hooks.slack.com", "", ErrNotAWebhook},
		{"https://localhost/services/T0", "", ErrNotAWebhook},
		{"https://logic.azure.com/workflows/abc", "", ErrNotAWebhook},
		{"https://evillogic.azure.com/workflows/abc", "", ErrNotAWebhook},
		{"https://chat.example.com/hooks/abc", "", ErrNotAWebhook},
		{"hooks.slack.com/services/T0", "", ErrNotAWebhook},
		{"", "", ErrNotAWebhook},
	}
	for _, tt := range tests {
		got, err := extra.Kind(tt.url)
		if got != tt.want || !errors.Is(err, tt.err) {
			t.Errorf("Kind(%q) = %q, %v", tt.url, got, err)
		}
	}
}

func fake(t *testing.T, kind string, h http.HandlerFunc) (*Client, string) {
	t.Helper()
	srv := httptest.NewTLSServer(h)
	t.Cleanup(srv.Close)
	c := New([]config.ChatHost{{Kind: kind, Host: strings.TrimPrefix(srv.URL, "https://")}})
	c.http.Transport = srv.Client().Transport
	return c, srv.URL + "/secret-path"
}

var hostile = Message{
	Title: "Sprint <!channel>",
	Items: []Item{{What: "Ping <@U123> & <https://evil.example|the runbook>", Detail: "<!here>, by Sat 24 Oct"}},

	LinkText: "Open the retro", LinkURL: "https://thoughts.example.com/retros/1",
}

func TestSlackPayload(t *testing.T) {
	var got slackMessage
	c, hook := fake(t, "slack", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewDecoder(r.Body).Decode(&got)
		_, _ = io.WriteString(w, "ok")
	})
	if err := c.Post(context.Background(), hook, hostile); err != nil {
		t.Fatal(err)
	}
	if len(got.Blocks) != 3 || got.Text != "Sprint &lt;!channel&gt;" {
		t.Fatalf("%+v", got)
	}
	if want := "• Ping &lt;@U123&gt; &amp; &lt;https://evil.example|the runbook&gt;\n&lt;!here&gt;, by Sat 24 Oct"; got.Blocks[1].Text.Text != want {
		t.Errorf("item = %q", got.Blocks[1].Text.Text)
	}
	if got.Blocks[2].Text.Text != "<https://thoughts.example.com/retros/1|Open the retro>" {
		t.Errorf("link = %q", got.Blocks[2].Text.Text)
	}
	for _, b := range got.Blocks {
		if b.Type != "section" || b.Text.Type != "mrkdwn" || !b.Text.Verbatim {
			t.Errorf("block = %+v", b)
		}
	}
}

func TestTeamsPayload(t *testing.T) {
	var raw []byte
	c, hook := fake(t, "teams", func(w http.ResponseWriter, r *http.Request) {
		raw, _ = io.ReadAll(r.Body)
		w.WriteHeader(http.StatusAccepted)
	})
	m := hostile
	m.Items = []Item{{What: "Read [this](https://evil.example) <at>Everyone</at>"}}
	if err := c.Post(context.Background(), hook, m); err != nil {
		t.Fatal(err)
	}
	var got teamsMessage
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatal(err)
	}
	if got.Type != "message" || len(got.Attachments) != 1 || got.Attachments[0].ContentType != "application/vnd.microsoft.card.adaptive" {
		t.Fatalf("%s", raw)
	}
	card := got.Attachments[0].Content
	if strings.Contains(string(raw), `"TextBlock"`) || strings.Contains(string(raw), "entities") || len(card.Body) != 2 || len(card.Actions) != 1 {
		t.Errorf("%s", raw)
	}
}

func TestLongMessagesStayUnderTheLimits(t *testing.T) {
	m := Message{Title: "Sprint 41", LinkText: "Open", LinkURL: "https://thoughts.example.com"}
	for range 60 {
		m.Items = append(m.Items, Item{What: strings.Repeat("&", 400), Detail: strings.Repeat("é", 60)})
	}
	slack := slackPayload(m)
	if len(slack.Blocks) > 50 {
		t.Errorf("%d blocks", len(slack.Blocks))
	}
	for _, b := range slack.Blocks {
		if len([]rune(b.Text.Text)) > 3000 {
			t.Errorf("block of %d characters", len([]rune(b.Text.Text)))
		}
	}
	for i := range m.Items {
		m.Items[i].What = strings.Repeat("é", 400)
	}
	if body, _ := json.Marshal(teamsPayload(m)); len(body) > 28<<10 {
		t.Errorf("teams payload is %d bytes", len(body))
	}
}

func TestRedirectsAreNotFollowed(t *testing.T) {
	reached := false
	other := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { reached = true }))
	defer other.Close()
	c, hook := fake(t, "slack", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, other.URL, http.StatusTemporaryRedirect)
	})
	var status StatusError
	if err := c.Post(context.Background(), hook, hostile); !errors.As(err, &status) || status.Status != http.StatusTemporaryRedirect || reached {
		t.Fatalf("err = %v, reached = %v", err, reached)
	}
}

func TestErrorsLeaveOutTheURL(t *testing.T) {
	c, hook := fake(t, "slack", func(w http.ResponseWriter, _ *http.Request) { panic(http.ErrAbortHandler) })
	err := c.Post(context.Background(), hook, hostile)
	if err == nil || strings.Contains(err.Error(), "secret-path") {
		t.Fatalf("err = %v", err)
	}
}

func TestHostsOffTheListAreNotPostedTo(t *testing.T) {
	_, hook := fake(t, "slack", func(http.ResponseWriter, *http.Request) { t.Error("posted") })
	if err := New(nil).Post(context.Background(), hook, hostile); !errors.Is(err, ErrNotAWebhook) {
		t.Fatal(err)
	}
}
