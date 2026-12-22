// Package chat posts to a team's Slack or Microsoft Teams channel through an
// incoming webhook.
package chat

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/ellgreen/thoughts/internal/config"
)

type Kind string

const (
	Slack Kind = "slack"
	Teams Kind = "teams"
)

func (k Kind) Name() string {
	if k == Teams {
		return "Teams"
	}
	return "Slack"
}

type Poster interface {
	// Kind says which service a webhook is for, or why it can't be used.
	Kind(webhook string) (Kind, error)
	Post(ctx context.Context, webhook string, m Message) error
}

// Message is plain text throughout: each service's encoder escapes it.
type Message struct {
	Title string
	Intro string
	Items []Item
	// LinkURL is empty when the install doesn't know its own address.
	LinkText string
	LinkURL  string
}

type Item struct {
	What   string
	Detail string
}

var (
	ErrNotAWebhook = errors.New("not a Slack or Teams webhook")
	ErrConnector   = errors.New("a retired Teams connector webhook")
)

// StatusError is an answer other than success. It leaves out the URL, which
// is a secret.
type StatusError struct{ Status int }

func (e StatusError) Error() string { return fmt.Sprintf("webhook answered %d", e.Status) }

// Gone is whether the webhook itself looks deleted or revoked, rather than
// the service having trouble.
func (e StatusError) Gone() bool {
	return e.Status == http.StatusNotFound || e.Status == http.StatusGone || e.Status == http.StatusForbidden || e.Status == http.StatusUnauthorized
}

type Client struct {
	http  *http.Client
	extra []config.ChatHost
}

func New(extra []config.ChatHost) *Client {
	return &Client{extra: extra, http: &http.Client{
		Timeout: 8 * time.Second,
		// A redirect could lead off the allowlist.
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}}
}

// Kind is the allowlist. Anyone signed in can set a webhook, so without it
// the server could be pointed at anything it can reach.
func (c *Client) Kind(webhook string) (Kind, error) {
	u, err := url.Parse(webhook)
	if err != nil || u.Scheme != "https" || u.User != nil || u.Fragment != "" || u.Opaque != "" {
		return "", ErrNotAWebhook
	}
	for _, h := range c.extra {
		if matches(h.Host, u.Host) {
			return Kind(h.Kind), nil
		}
	}
	host := strings.TrimSuffix(u.Host, ":443")
	switch {
	case matches("hooks.slack.com", host) && strings.HasPrefix(u.Path, "/services/"):
		return Slack, nil
	case (matches("*.api.powerplatform.com", host) || matches("*.logic.azure.com", host)) && strings.Contains(u.Path, "/workflows/"):
		return Teams, nil
	case matches("*.webhook.office.com", host):
		return "", ErrConnector
	}
	return "", ErrNotAWebhook
}

func matches(pattern, host string) bool {
	host = strings.ToLower(host)
	if suffix, ok := strings.CutPrefix(pattern, "*"); ok {
		return len(host) > len(suffix) && strings.HasSuffix(host, suffix)
	}
	return host == pattern
}

// Post checks the webhook again, so taking a host off the allowlist stops
// posts to webhooks saved while it was on.
func (c *Client) Post(ctx context.Context, webhook string, m Message) error {
	kind, err := c.Kind(webhook)
	if err != nil {
		return err
	}
	var payload any
	if kind == Teams {
		payload = teamsPayload(m)
	} else {
		payload = slackPayload(m)
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, webhook, bytes.NewReader(body))
	if err != nil {
		return ErrNotAWebhook
	}
	req.Header.Set("Content-Type", "application/json")
	res, err := c.http.Do(req)
	if err != nil {
		// url.Error's text includes the whole URL.
		var ue *url.Error
		if errors.As(err, &ue) {
			err = ue.Err
		}
		return fmt.Errorf("posting to %s: %w", kind.Name(), err)
	}
	defer res.Body.Close()
	_, _ = io.Copy(io.Discard, io.LimitReader(res.Body, 4<<10))
	if res.StatusCode < 200 || res.StatusCode > 299 {
		return StatusError{Status: res.StatusCode}
	}
	return nil
}
