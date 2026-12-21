package routes

import (
	"time"

	"gorm.io/gorm"

	"github.com/chaanto/e-profile/portfolio/inbox"
	"github.com/chaanto/e-profile/portfolio/resources"
	"github.com/chaanto/plaguin/sdk/core"
)

// admit locks the inbox until tx ends, then decides on a message from email at address with the
// counts at bounds. A second send waits at the lock, so it counts the first one's message.
func admit(tx *gorm.DB, bounds inbox.Bounds, email, address string) (inbox.Decision, error) {
	if err := tx.Exec("SELECT pg_advisory_xact_lock(hashtext(?))", inboxLock).Error; err != nil {
		return 0, err
	}
	counts, err := countInbox(tx, bounds, email, address)
	if err != nil {
		return 0, err
	}
	return inbox.Admit(counts), nil
}

// countInbox counts what the inbox rules weigh: the month's messages, and the past hour's from
// email and from address.
func countInbox(db *gorm.DB, bounds inbox.Bounds, email, address string) (inbox.Counts, error) {
	month, err := countMonth(db, bounds)
	if err != nil {
		return inbox.Counts{}, err
	}
	var hour struct{ SenderHour, NetworkHour int }
	err = db.Model(&resources.Message{}).
		Select("count(*) FILTER (WHERE email = ?) AS sender_hour, count(*) FILTER (WHERE network_address = ?) AS network_hour", email, address).
		Where("created_at >= ?", bounds.HourAgo).Scan(&hour).Error
	return inbox.Counts{Month: month, SenderHour: hour.SenderHour, NetworkHour: hour.NetworkHour}, err
}

// countMonth counts the messages since the month began in Charlie's zone.
func countMonth(db *gorm.DB, bounds inbox.Bounds) (int, error) {
	var month int64
	err := db.Model(&resources.Message{}).Where("created_at >= ?", bounds.MonthStart).Count(&month).Error
	return int(month), err
}

// readInbox is the inbox state this month, for the page to show the form, a notice or neither.
func readInbox(db *gorm.DB, bounds inbox.Bounds) (inboxAnswer, error) {
	month, err := countMonth(db, bounds)
	if err != nil {
		return inboxAnswer{}, err
	}
	return inboxAnswer{State: inbox.StateOf(month), Reopens: bounds.Reopens.Format(time.DateOnly)}, nil
}

// saveMessage stores an admitted message as received at now from address.
func saveMessage(tx *gorm.DB, message inbox.Message, address string, now time.Time) error {
	return tx.Create(&resources.Message{Base: core.Base{CreatedAt: now, UpdatedAt: now}, Name: message.Name(),
		Email: message.Email(), Text: message.Text(), NetworkAddress: address}).Error
}
