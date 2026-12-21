// Package inbox holds the owner's rules for the site's contact form: what a guest message must contain and when the inbox takes one.
package inbox

import (
	"maps"
	"regexp"
	"slices"
	"strings"
	"time"
)

// Field keys and codes the site's page reads to show a hint beside each field.
const (
	fieldName    = "name"
	fieldEmail   = "email"
	fieldMessage = "message"
	codeRequired = "required"
	codeInvalid  = "invalid"
)

// emailPattern is the check the site's page runs, so the server never refuses an address the page accepted.
var emailPattern = regexp.MustCompile(`^[^\s@]+@[^\s@]+\.[^\s@]+$`)

// Message is a guest's note to the owner that already meets the contact form rules.
type Message struct {
	name  string
	email string
	text  string
}

// Name is how the guest signs the message.
func (message Message) Name() string { return message.name }

// Email is the address the owner replies to.
func (message Message) Email() string { return message.email }

// Text is what the guest wants to tell the owner.
func (message Message) Text() string { return message.text }

// FieldErrors names every field a guest must fix before the message is accepted, each with a code the page turns into a hint.
type FieldErrors map[string]string

// Error lists the fields in alphabetical order so the same mistake always logs the same line.
func (fieldErrors FieldErrors) Error() string {
	fields := slices.Sorted(maps.Keys(fieldErrors))
	parts := make([]string, 0, len(fields))
	for _, field := range fields {
		parts = append(parts, field+" "+fieldErrors[field])
	}
	return "message rejected: " + strings.Join(parts, ", ")
}

// NewMessage accepts a guest message only with a name, a well-formed email and some text, ignoring surrounding spaces, and reports every missing or bad field at once.
func NewMessage(name, email, text string) (Message, error) {
	message := Message{
		name:  strings.TrimSpace(name),
		email: strings.TrimSpace(email),
		text:  strings.TrimSpace(text),
	}
	fieldErrors := FieldErrors{}
	if message.name == "" {
		fieldErrors[fieldName] = codeRequired
	}
	switch {
	case message.email == "":
		fieldErrors[fieldEmail] = codeRequired
	case !emailPattern.MatchString(message.email):
		fieldErrors[fieldEmail] = codeInvalid
	}
	if message.text == "" {
		fieldErrors[fieldMessage] = codeRequired
	}
	if len(fieldErrors) > 0 {
		return Message{}, fieldErrors
	}
	return message, nil
}

// State tells guests how much room the inbox has left this month.
type State string

// States in the order the inbox fills up over a month.
const (
	Open    State = "open"
	Filling State = "filling"
	Full    State = "full"
)

const (
	// Capacity is how many messages the owner takes per calendar month.
	Capacity = 10
	// FillingFrom is the monthly count from which guests are warned that the inbox is filling.
	FillingFrom = 6
	// HourlyLimit is how many messages one sender may send within one hour.
	HourlyLimit = 5
)

// StateOf shows the inbox as open below FillingFrom messages this month, filling below Capacity, and full from Capacity.
func StateOf(monthCount int) State {
	switch {
	case monthCount >= Capacity:
		return Full
	case monthCount >= FillingFrom:
		return Filling
	default:
		return Open
	}
}

// Counts are the messages the inbox rules weigh: this month's total, and this hour's from the sender's email and from their network address.
type Counts struct {
	Month       int
	SenderHour  int
	NetworkHour int
}

// Decision is the inbox's answer to a guest who sends a message.
type Decision int

// Answers start at one so a zero Decision never reads as admitted.
const (
	Admitted Decision = iota + 1
	InboxFull
	TooMany
)

// Admit takes a message unless the month's inbox is full or the sender's email or network address reached the hourly limit, and a full inbox is the answer that wins.
func Admit(counts Counts) Decision {
	switch {
	case counts.Month >= Capacity:
		return InboxFull
	case counts.SenderHour >= HourlyLimit || counts.NetworkHour >= HourlyLimit:
		return TooMany
	default:
		return Admitted
	}
}

// Bounds are the moments the inbox rules count from: the start of this month, one hour ago, and when a full inbox reopens.
type Bounds struct {
	MonthStart time.Time
	HourAgo    time.Time
	Reopens    time.Time
}

const firstDayOfMonth = 1

// Window runs the monthly quota from midnight on the 1st in the owner's zone to midnight on the next 1st, and the sender limit over the past hour.
func Window(now time.Time, zone *time.Location) Bounds {
	local := now.In(zone)
	monthStart := time.Date(local.Year(), local.Month(), firstDayOfMonth, 0, 0, 0, 0, zone)
	return Bounds{
		MonthStart: monthStart,
		HourAgo:    now.Add(-time.Hour),
		Reopens:    monthStart.AddDate(0, 1, 0),
	}
}
