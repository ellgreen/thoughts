package v1import

import (
	"bytes"
	"encoding/base64"
	"errors"
	"os"
	"strconv"
	"time"

	"github.com/gorilla/securecookie"
)

// V1Cookie is the name of v1's session cookie.
const V1Cookie = "session"

// v1 used gorilla/sessions' cookie store with only a hash key, so its
// cookies are signed gob, not encrypted, and last 30 days.
const v1CookieAge = 30 * 24 * time.Hour

// Sessions recognises v1 session cookies, so people stay signed in as
// themselves across the upgrade.
type Sessions struct {
	codec *securecookie.SecureCookie
	now   func() time.Time
}

// LoadSessions reads v1's key, or returns nil when there is no key file,
// as on a fresh v2 install.
func LoadSessions(path string) (*Sessions, error) {
	key, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) || (err == nil && len(key) == 0) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	// securecookie checks the age against time.Now with no way to change it,
	// so it only checks the signature here and UserID checks the age.
	codec := securecookie.New(key, nil).MaxAge(0)
	return &Sessions{codec: codec, now: time.Now}, nil
}

// WithClock returns a copy that judges a cookie's age against now.
func (s *Sessions) WithClock(now func() time.Time) *Sessions {
	if s == nil {
		return nil
	}
	return &Sessions{codec: s.codec, now: now}
}

// UserID returns the user a valid v1 cookie value was issued to.
func (s *Sessions) UserID(value string) (string, bool) {
	if s == nil {
		return "", false
	}
	values := map[any]any{}
	if err := s.codec.Decode(V1Cookie, value, &values); err != nil {
		return "", false
	}
	if issued, ok := issuedAt(value); !ok || s.now().Sub(issued) > v1CookieAge {
		return "", false
	}
	id, ok := values["user_id"].(string)
	return id, ok && id != ""
}

// issuedAt reads the timestamp securecookie puts first in a value it signed:
// base64 of "time|payload|mac".
func issuedAt(value string) (time.Time, bool) {
	raw, err := base64.URLEncoding.DecodeString(value)
	if err != nil {
		return time.Time{}, false
	}
	unix, err := strconv.ParseInt(string(raw[:max(bytes.IndexByte(raw, '|'), 0)]), 10, 64)
	if err != nil {
		return time.Time{}, false
	}
	return time.Unix(unix, 0), true
}
