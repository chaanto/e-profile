package routes

import (
	"fmt"
	"testing"
	"time"

	"gorm.io/gorm"

	"github.com/chaanto/e-profile/portfolio/inbox"
	"github.com/chaanto/e-profile/portfolio/resources"
	"github.com/chaanto/plaguin/sdk/core"
	"github.com/chaanto/plaguin/sdk/core/schematest"
)

// testYear is a century ahead, so no message the end-to-end tests save at today's date falls in
// these windows. The scenarios keep their month, day and time.
const testYear = 2126

// tokyo is a moment in Charlie's zone in testYear.
func tokyo(month time.Month, day, hour, minute, second int) time.Time {
	return time.Date(testYear, month, day, hour, minute, second, 0, ownerZone)
}

// sent is a message already saved: when, from which email and from which network address.
type sent struct {
	at             time.Time
	email, address string
}

// arrived saves m as the send route would have.
func arrived(t *testing.T, db *gorm.DB, m sent) {
	t.Helper()
	record := resources.Message{Base: core.Base{CreatedAt: m.at, UpdatedAt: m.at}, Name: "Guest", Email: m.email,
		Text: "A message from the contact form.", NetworkAddress: m.address}
	if err := db.Create(&record).Error; err != nil {
		t.Fatal(err)
	}
}

// halfHour spaces five messages over 30 minutes.
var halfHour = []time.Duration{0, 7 * time.Minute, 15 * time.Minute, 22 * time.Minute, 30 * time.Minute}

// burst is five messages over the half hour from start, the i-th from email(i) at address(i).
func burst(start time.Time, email, address func(i int) string) []sent {
	out := make([]sent, 0, len(halfHour))
	for i, offset := range halfHour {
		out = append(out, sent{at: start.Add(offset), email: email(i), address: address(i)})
	}
	return out
}

func same(value string) func(int) string { return func(int) string { return value } }

func numbered(format string) func(int) string {
	return func(i int) string { return fmt.Sprintf(format, i+1) }
}

func TestHourlyLimit(t *testing.T) {
	cases := []struct {
		name           string
		given          []sent
		at             time.Time
		email, address string
		want           inbox.Decision
	}{
		{name: "a 6th message from one email within the hour is refused, from any network",
			given: burst(tokyo(12, 17, 10, 0, 0), same("aiko@example.com"), numbered("198.51.100.%d")),
			at:    tokyo(12, 17, 10, 40, 0), email: "aiko@example.com", address: "203.0.113.7", want: inbox.TooMany},
		{name: "a 6th message from one network within the hour is refused, with any email",
			given: burst(tokyo(12, 17, 10, 0, 0), numbered("guest%d@example.com"), same("198.51.100.1")),
			at:    tokyo(12, 17, 10, 40, 0), email: "ken@example.com", address: "198.51.100.1", want: inbox.TooMany},
		{name: "a 6th message is admitted once the first has left the hour",
			given: burst(tokyo(12, 17, 9, 0, 0), same("aiko@example.com"), same("198.51.100.1")),
			at:    tokyo(12, 17, 10, 1, 0), email: "aiko@example.com", address: "198.51.100.1", want: inbox.Admitted},
		{name: "a 6th message is refused while the first is exactly one hour old",
			given: burst(tokyo(12, 17, 9, 0, 0), same("aiko@example.com"), same("198.51.100.1")),
			at:    tokyo(12, 17, 10, 0, 0), email: "aiko@example.com", address: "198.51.100.1", want: inbox.TooMany},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// Given the messages already saved this hour
			tx := schematest.Open(t).Begin()
			defer tx.Rollback()
			for _, m := range tc.given {
				arrived(t, tx, m)
			}

			// When the guest sends at the scenario's time
			decision, err := admit(tx, inbox.Window(tc.at, ownerZone), tc.email, tc.address)

			// Then the inbox answers as the scenario says
			if err != nil || decision != tc.want {
				t.Errorf("decision = %d, %v; want %d", decision, err, tc.want)
			}
		})
	}
}

func TestMonthlyState(t *testing.T) {
	december := make([]sent, 0, 10)
	for day := 2; day <= 10; day++ {
		december = append(december, sent{at: tokyo(12, day, 9, 0, 0), email: fmt.Sprintf("guest%d@example.com", day), address: "198.51.100.1"})
	}
	cases := []struct {
		name  string
		given []sent
		want  inboxAnswer
	}{
		{name: "ten messages since midnight on the 1st in Tokyo make the inbox full",
			given: append([]sent{{at: tokyo(12, 1, 0, 0, 0), email: "first@example.com", address: "198.51.100.1"}}, december...),
			want:  inboxAnswer{State: inbox.Full, Reopens: "2127-01-01"}},
		{name: "a message one second before midnight on the 1st in Tokyo counts for November",
			given: append([]sent{{at: tokyo(11, 30, 23, 59, 59), email: "late@example.com", address: "198.51.100.1"}}, december...),
			want:  inboxAnswer{State: inbox.Filling, Reopens: "2127-01-01"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// Given the messages saved around the start of December
			tx := schematest.Open(t).Begin()
			defer tx.Rollback()
			for _, m := range tc.given {
				arrived(t, tx, m)
			}

			// When a guest opens Contact on 17 December
			answer, err := readInbox(tx, inbox.Window(tokyo(12, 17, 10, 0, 0), ownerZone))

			// Then the inbox shows the scenario's state and the day it reopens
			if err != nil || answer != tc.want {
				t.Errorf("inbox = %+v, %v; want %+v", answer, err, tc.want)
			}
		})
	}
}

// The second send of TestConcurrentSendsAtNineMessages waits on the inbox lock, which the test sees
// within lockWait, checking every lockPoll.
const (
	lockWait = 5 * time.Second
	lockPoll = 10 * time.Millisecond
)

// outcome is how one concurrent send ended.
type outcome struct {
	decision inbox.Decision
	err      error
}

func TestConcurrentSendsAtNineMessages(t *testing.T) {
	// Given 9 December messages, committed so both guests' connections see them
	db := schematest.Open(t)
	now := tokyo(12, 17, 10, 0, 0)
	bounds := inbox.Window(now, ownerZone)
	removeMonth(t, db, bounds)
	t.Cleanup(func() { removeMonth(t, db, bounds) })
	for day := 1; day <= 9; day++ {
		arrived(t, db, sent{at: tokyo(12, day, 9, 0, 0), email: fmt.Sprintf("guest%d@example.com", day), address: "198.51.100.1"})
	}

	// When the first guest's message is admitted and saved, and the second guest sends before the
	// first commits
	first := db.Begin()
	defer first.Rollback()
	firstDecision, err := send(first, now, "aiko@example.com", "203.0.113.1")
	if err != nil {
		t.Fatal(err)
	}
	started, done := make(chan int, 1), make(chan outcome, 1)
	go func() { done <- sendAlone(db, now, "ken@example.com", "203.0.113.2", started) }()
	ended := waitForLockOrEnd(t, db, <-started, done)
	if err := first.Commit().Error; err != nil {
		t.Fatal(err)
	}
	second := ended
	if second == nil {
		result := <-done
		second = &result
	}

	// Then the first is taken, the second finds the inbox full, and December holds 10 messages
	if firstDecision != inbox.Admitted || second.err != nil || second.decision != inbox.InboxFull {
		t.Errorf("decisions = %d then %d, %v; want %d then %d", firstDecision, second.decision, second.err, inbox.Admitted, inbox.InboxFull)
	}
	var saved int64
	if err := db.Model(&resources.Message{}).Where("created_at >= ? AND created_at < ?", bounds.MonthStart, bounds.Reopens).Count(&saved).Error; err != nil {
		t.Fatal(err)
	}
	if saved != 10 {
		t.Errorf("December holds %d messages, want 10", saved)
	}
}

// send runs the send route's steps in tx at now: admit a message from email at address, and save
// it when admitted.
func send(tx *gorm.DB, now time.Time, email, address string) (inbox.Decision, error) {
	decision, err := admit(tx, inbox.Window(now, ownerZone), email, address)
	if err != nil || decision != inbox.Admitted {
		return decision, err
	}
	message, err := inbox.NewMessage("Guest", email, "A message from the contact form.")
	if err != nil {
		return decision, err
	}
	return decision, saveMessage(tx, message, address, now)
}

// sendAlone is send in a transaction of its own, run by a goroutine: it reports the connection's
// process ID on started, then commits what it saved.
func sendAlone(db *gorm.DB, now time.Time, email, address string, started chan<- int) outcome {
	tx := db.Begin()
	defer tx.Rollback()
	var pid int
	err := tx.Raw("SELECT pg_backend_pid()").Scan(&pid).Error
	started <- pid
	if err != nil {
		return outcome{err: err}
	}
	decision, err := send(tx, now, email, address)
	if err != nil {
		return outcome{err: err}
	}
	return outcome{decision: decision, err: tx.Commit().Error}
}

// waitForLockOrEnd waits until the connection pid waits on a lock, answering nil, or until its send
// ends first, answering how it ended.
func waitForLockOrEnd(t *testing.T, db *gorm.DB, pid int, done <-chan outcome) *outcome {
	t.Helper()
	for deadline := time.Now().Add(lockWait); time.Now().Before(deadline); time.Sleep(lockPoll) {
		select {
		case result := <-done:
			return &result
		default:
		}
		var waiting bool
		if err := db.Raw("SELECT coalesce(wait_event_type = 'Lock', false) FROM pg_stat_activity WHERE pid = ?", pid).Scan(&waiting).Error; err != nil {
			t.Fatal(err)
		}
		if waiting {
			return nil
		}
	}
	t.Fatalf("the second send neither waited on a lock nor ended within %s", lockWait)
	return nil
}

// removeMonth deletes the messages of bounds' month, which only these tests write in testYear.
func removeMonth(t *testing.T, db *gorm.DB, bounds inbox.Bounds) {
	t.Helper()
	err := db.Where("created_at >= ? AND created_at < ?", bounds.MonthStart, bounds.Reopens).Delete(&resources.Message{}).Error
	if err != nil {
		t.Fatal(err)
	}
}
