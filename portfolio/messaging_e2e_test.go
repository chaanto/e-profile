package portfolio_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"image"
	"image/jpeg"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/chaanto/e-profile/portfolio/resources"
	"github.com/chaanto/plaguin/sdk/core/schematest"
	"github.com/chaanto/plaguin/sdk/e2etest"
)

const (
	ownerEmail   = "owner@example.com"
	guestEmail   = "aiko@example.com"
	guestText    = "Hello, could we talk next week?"
	inboxCap     = 10 // What the owner takes a month, written out so the test does not trust the code's constant
	sendPath     = "/v1/portfolio/messages"
	messagesPath = "/portfolio/messages"
)

// site is the site's server: its backend key, and the database to set the inbox up with.
type site struct {
	*e2etest.Client
	db  *gorm.DB
	key string
}

// startSite serves the app with an empty inbox, the owner's email set and the site's key created,
// and puts every switch back when the test ends.
func startSite(t *testing.T) site {
	t.Helper()
	c := startPortfolio(t)
	db := schematest.Open(t)
	emptyInbox(t, db)
	t.Cleanup(func() { emptyInbox(t, db) })
	c.Expect(http.MethodPut, "/core/settings", map[string]string{"portfolio.owner_email": ownerEmail}, http.StatusOK)
	t.Cleanup(func() { c.Do(http.MethodPut, "/core/settings", map[string]string{"portfolio.owner_email": ""}) })
	offerToKeys(t, c, "portfolio POST /messages", "portfolio GET /inbox", "portfolio GET /photo")
	return site{Client: c, db: db, key: backendKey(t, c, "portfolio.messages.send", "portfolio.inbox.read", "portfolio.photo.read")}
}

// emptyInbox removes this month's messages and the emails queued for the owner.
func emptyInbox(t *testing.T, db *gorm.DB) {
	t.Helper()
	recently := time.Now().AddDate(0, -1, 0)
	if err := db.Where("created_at >= ? AND created_at < ?", recently, time.Now().AddDate(0, 1, 0)).Delete(&resources.Message{}).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Exec("DELETE FROM core.jobs WHERE type = 'core.email' AND payload->>'to' = ?", ownerEmail).Error; err != nil {
		t.Fatal(err)
	}
}

// arrived saves count messages received now, each from its own guest and network.
func (s site) arrived(t *testing.T, count int) {
	t.Helper()
	for i := range count {
		message := resources.Message{Name: fmt.Sprintf("Guest %d", i+1), Email: fmt.Sprintf("guest%d@example.com", i+1), Text: guestText,
			NetworkAddress: fmt.Sprintf("198.51.100.%d", i+1)}
		if err := s.db.Create(&message).Error; err != nil {
			t.Fatal(err)
		}
	}
}

// newRequestID is an Idempotency-Key no other send used.
func newRequestID() string { return uuid.NewString() }

// send posts a guest's message as the site's server does.
func (s site) send(name, email, text, requestID string) e2etest.Response {
	return s.KeyRequestWith(http.MethodPost, sendPath, s.key, "", map[string]string{"Idempotency-Key": requestID, "X-Forwarded-For": "203.0.113.7"},
		map[string]string{"name": name, "email": email, "message": text})
}

// saved is how many messages the inbox holds, and queued how many emails wait for the owner.
func (s site) saved(t *testing.T) (messages, queued int64) {
	t.Helper()
	if err := s.db.Model(&resources.Message{}).Where("created_at >= ?", time.Now().Add(-time.Hour)).Where("created_at < ?", time.Now().Add(time.Hour)).Count(&messages).Error; err != nil {
		t.Fatal(err)
	}
	if err := s.db.Table("core.jobs").Where("type = 'core.email' AND payload->>'to' = ?", ownerEmail).Count(&queued).Error; err != nil {
		t.Fatal(err)
	}
	return messages, queued
}

func (s site) expectSaved(t *testing.T, wantMessages, wantQueued int64) {
	t.Helper()
	if messages, queued := s.saved(t); messages != wantMessages || queued != wantQueued {
		t.Errorf("messages, emails = %d, %d; want %d, %d", messages, queued, wantMessages, wantQueued)
	}
}

// The mail server in these tests is down, so an email counts once it is queued with the message.
func TestMessageIsSavedAndEmailedOnceForADoubleClick(t *testing.T) {
	// Given an empty inbox
	s := startSite(t)

	// When a guest's double click sends one message twice
	requestID := newRequestID()
	first := s.send("Aiko Tanaka", guestEmail, guestText, requestID)
	second := s.send("Aiko Tanaka", guestEmail, guestText, requestID)

	// Then both are answered as sent, and one message and one email exist
	if first.Status != http.StatusCreated || second.Status != http.StatusCreated {
		t.Errorf("sends = %d %s, %d %s; want 201 twice", first.Status, first.Body, second.Status, second.Body)
	}
	s.expectSaved(t, 1, 1)
}

func TestMessageWithABadFieldIsRefusedNamingIt(t *testing.T) {
	s := startSite(t)
	for _, tc := range []struct{ scenario, name, email, text, field, code string }{
		{"an empty name", "", guestEmail, guestText, "name", "required"},
		{"an email without a domain", "Aiko Tanaka", "aiko@", guestText, "email", "invalid"},
		{"an empty message", "Aiko Tanaka", guestEmail, "", "message", "required"},
	} {
		t.Run(tc.scenario, func(t *testing.T) {
			// Given the empty inbox started above

			// When a guest sends the message
			res := s.send(tc.name, tc.email, tc.text, newRequestID())

			// Then it is refused with that field's code, and nothing is saved or emailed
			var refusal struct {
				FieldCodes map[string]struct{ Code string } `json:"field_codes"`
			}
			_ = json.Unmarshal(res.Body, &refusal) // The status check below reports a body that isn't JSON
			if res.Status != http.StatusUnprocessableEntity || len(refusal.FieldCodes) != 1 || refusal.FieldCodes[tc.field].Code != tc.code {
				t.Errorf("send = %d %s, want 422 with only %s %s", res.Status, res.Body, tc.field, tc.code)
			}
			s.expectSaved(t, 0, 0)
		})
	}
}

func TestSendToAFullInboxIsRefused(t *testing.T) {
	// Given a month that already took every message
	s := startSite(t)
	s.arrived(t, inboxCap)

	// When a guest who opened the form earlier sends
	res := s.send("Aiko Tanaka", guestEmail, guestText, newRequestID())

	// Then the inbox answers that it is full, and nothing is added
	if res.Status != http.StatusConflict || !strings.Contains(string(res.Body), "inbox_full") {
		t.Errorf("send = %d %s, want 409 inbox_full", res.Status, res.Body)
	}
	s.expectSaved(t, inboxCap, 0)
}

func TestInboxStateFollowsTheMonthsMessages(t *testing.T) {
	s := startSite(t)
	for _, tc := range []struct {
		scenario string
		arrived  int
		want     string
	}{
		{"five messages leave it open", 5, "open"},
		{"six messages make it filling", 6, "filling"},
		{"ten messages make it full", 10, "full"},
	} {
		t.Run(tc.scenario, func(t *testing.T) {
			// Given the month's messages
			emptyInbox(t, s.db)
			s.arrived(t, tc.arrived)

			// When the site asks for the inbox
			var answer struct{ State string }
			res := s.KeyRequest(http.MethodGet, "/v1/portfolio/inbox", s.key, "", nil)
			res.JSON(t, &answer)

			// Then it answers the state
			if answer.State != tc.want {
				t.Errorf("inbox = %d %s, want %s", res.Status, res.Body, tc.want)
			}
		})
	}
}

func TestMessagesAreNotReadableFromOutside(t *testing.T) {
	s := startSite(t)
	s.arrived(t, 3)
	for _, tc := range []struct {
		scenario string
		read     func() e2etest.Response
	}{
		{"nobody signed in", func() e2etest.Response { return s.Bare(http.MethodGet, messagesPath, "") }},
		{"the site's key", func() e2etest.Response { return s.KeyRequest(http.MethodGet, sendPath, s.key, "", nil) }},
	} {
		t.Run(tc.scenario, func(t *testing.T) {
			// Given the three saved messages above

			// When they are asked for
			res := tc.read()

			// Then the answer is a refusal without any text or sender
			if res.Status < http.StatusBadRequest || strings.Contains(string(res.Body), guestText) || strings.Contains(string(res.Body), "guest1@example.com") {
				t.Errorf("read = %d %s, want a refusal", res.Status, res.Body)
			}
		})
	}
}

func TestMessagesListNewestFirst(t *testing.T) {
	// Given messages from guests 1, 2 and 3, in that order
	s := startSite(t)
	s.arrived(t, 3)

	// When the owner opens Messages
	var list struct{ Items []resources.Message }
	s.Expect(http.MethodGet, messagesPath, nil, http.StatusOK).JSON(t, &list)

	// Then the newest is first, each with its sender, text and time
	names := make([]string, 0, len(list.Items))
	for _, message := range list.Items {
		names = append(names, message.Name)
		if message.Email == "" || message.Text != guestText || message.CreatedAt.IsZero() {
			t.Errorf("message = %+v, want its email, text and time", message)
		}
	}
	if len(names) < 3 || !slices.Equal(names[:3], []string{"Guest 3", "Guest 2", "Guest 1"}) {
		t.Errorf("messages = %v, want Guest 3, 2, 1", names)
	}
}

func TestUploadedPhotoIsServedToTheSite(t *testing.T) {
	// Given no photo, which the site is told
	s := startSite(t)
	removePhoto := func() { s.db.Exec("DELETE FROM portfolio.photos") }
	removePhoto()
	t.Cleanup(removePhoto)
	if res := s.KeyRequest(http.MethodGet, "/v1/portfolio/photo", s.key, "", nil); res.Status != http.StatusNotFound {
		t.Fatalf("photo before any upload = %d, want 404", res.Status)
	}
	var photo bytes.Buffer
	if err := jpeg.Encode(&photo, image.NewGray(image.Rect(0, 0, 8, 8)), nil); err != nil {
		t.Fatal(err)
	}

	// When the owner uploads a JPEG
	upload := s.PostFile("/portfolio/photo", "file", "me.jpg", photo.Bytes(), nil)

	// Then the site gets the same bytes as a JPEG
	served := s.KeyRequest(http.MethodGet, "/v1/portfolio/photo", s.key, "", nil)
	if upload.Status != http.StatusNoContent || served.Header.Get("Content-Type") != "image/jpeg" || !bytes.Equal(served.Body, photo.Bytes()) {
		t.Errorf("upload = %d %s; served %d %s, %d bytes; want the %d uploaded", upload.Status, upload.Body, served.Status,
			served.Header.Get("Content-Type"), len(served.Body), photo.Len())
	}
}
