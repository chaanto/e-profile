// Package routes serves the site's contact form, the inbox state and Charlie's photo. Each handler
// binds the request, asks the inbox package's rules, and writes the answer.
package routes

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"github.com/chaanto/e-profile/portfolio/inbox"
	"github.com/chaanto/plaguin/sdk/core"
	"github.com/chaanto/plaguin/sdk/core/respond"
)

// OwnerEmailSetting is the setting holding the address each admitted message is emailed to.
const OwnerEmailSetting = "portfolio.owner_email"

// sendUseCase names the contact form's send in logs.
const sendUseCase = "portfolio.messages.send"

// inboxLock names the transaction lock taken before counting, so two sends at 9 messages count one
// after the other and the month never reaches 11.
const inboxLock = "portfolio.inbox"

// ownerZone is where Charlie lives: the monthly quota turns over at midnight on the 1st there. The
// server binary embeds the zone database (plaguin's server package imports time/tzdata).
var ownerZone = mustLoadZone("Asia/Tokyo")

func mustLoadZone(name string) *time.Location {
	zone, err := time.LoadLocation(name)
	if err != nil {
		panic(fmt.Sprintf("portfolio: load time zone %s: %v", name, err))
	}
	return zone
}

// Answers a send ends with besides 201, in plaguin's error shape. The page words each by its code.
var (
	invalidMessage = respond.APIError{Status: http.StatusUnprocessableEntity, Code: respond.InvalidInput.Code, Message: respond.InvalidInput.Message}
	inboxFull      = respond.APIError{Status: http.StatusConflict, Code: "inbox_full", Message: "The inbox is full this month."}
	tooMany        = respond.APIError{Status: http.StatusTooManyRequests, Code: "too_many", Message: "Too many messages. Try again later."}
	mailNotSetUp   = respond.MailNotConfigured.WithMessage("Messages can't be sent yet: email to the site's owner isn't set up.")
)

// requiredCode is the field code both plaguin's validation and inbox.NewMessage give a missing field.
const requiredCode = "required"

// messageInput is the contact form as the site's server forwards it.
type messageInput struct {
	Name    string `json:"name"`
	Email   string `json:"email"`
	Message string `json:"message"`
}

// inboxAnswer is how full the inbox is this month, and the day a full inbox takes messages again.
type inboxAnswer struct {
	State   inbox.State `json:"state"`
	Reopens string      `json:"reopens"`
}

// SendMessage serves POST /messages: a guest's message is saved and emailed to Charlie when the
// inbox admits it.
func SendMessage(svc *core.Services) gin.HandlerFunc {
	return func(c *gin.Context) {
		var input messageInput
		if !respond.BindJSON(c, &input) {
			return
		}
		message, err := inbox.NewMessage(input.Name, input.Email, input.Message)
		if err != nil {
			core.Respond(c, fieldProblems(err), 0, nil)
			return
		}
		ctx := c.Request.Context()
		owner, err := ownerAddress(ctx, svc)
		if err != nil {
			core.Respond(c, err, 0, nil)
			return
		}
		now, address := time.Now(), c.ClientIP()
		body, err := core.IdempotentTransaction(c, svc.DB, http.StatusCreated, func(tx *gorm.DB) (any, error) {
			return takeMessage(ctx, tx, svc.Mail, owner, message, address, now)
		})
		core.Respond(c, err, http.StatusCreated, body)
	}
}

// InboxState serves GET /inbox: whether the inbox is open, filling or full this month. Every
// caller gets the same answer.
func InboxState(svc *core.Services) gin.HandlerFunc {
	return func(c *gin.Context) {
		answer, err := readInbox(svc.DB.WithContext(c.Request.Context()), inbox.Window(time.Now(), ownerZone))
		core.Respond(c, err, http.StatusOK, answer)
	}
}

// fieldProblems words the fields inbox.NewMessage refused in plaguin's error shape.
func fieldProblems(err error) error {
	var fieldErrors inbox.FieldErrors
	if !errors.As(err, &fieldErrors) {
		return fmt.Errorf("%s: check message: %w", sendUseCase, err)
	}
	sentences := make(map[string]string, len(fieldErrors))
	codes := make(map[string]respond.FieldError, len(fieldErrors))
	for field, code := range fieldErrors {
		sentences[field] = "This value is not valid."
		if code == requiredCode {
			sentences[field] = "This field is required."
		}
		codes[field] = respond.FieldError{Code: code}
	}
	return invalidMessage.WithFields(sentences).WithFieldCodes(codes).Err(err.Error())
}

// ownerAddress is where admitted messages are emailed. While it is unset a send is refused, since
// a saved message nobody hears about would look sent to the guest.
func ownerAddress(ctx context.Context, svc *core.Services) (string, error) {
	values, err := svc.Settings.Values(ctx)
	if err != nil {
		return "", fmt.Errorf("%s: read setting %s: %w", sendUseCase, OwnerEmailSetting, err)
	}
	owner := strings.TrimSpace(values[OwnerEmailSetting])
	if owner == "" {
		slog.ErrorContext(ctx, "message refused: the owner's email is not set", "use_case", sendUseCase, "setting", OwnerEmailSetting)
		return "", mailNotSetUp.Err("owner email not set")
	}
	return owner, nil
}

// takeMessage saves the message and queues its email to owner when the inbox admits it at now,
// and answers the inbox state that follows.
func takeMessage(ctx context.Context, tx *gorm.DB, mailer *core.Mailer, owner string, message inbox.Message, address string, now time.Time) (inboxAnswer, error) {
	bounds := inbox.Window(now, ownerZone)
	decision, err := admit(tx, bounds, message.Email(), address)
	if err != nil {
		return inboxAnswer{}, fmt.Errorf("%s: count the inbox: %w", sendUseCase, err)
	}
	switch decision {
	case inbox.Admitted:
	case inbox.InboxFull:
		return inboxAnswer{}, inboxFull.Err("inbox full")
	case inbox.TooMany:
		return inboxAnswer{}, tooMany.Err("hourly limit reached")
	default:
		return inboxAnswer{}, fmt.Errorf("%s: unknown inbox decision %d", sendUseCase, decision)
	}
	if err := saveMessage(tx, message, address, now); err != nil {
		return inboxAnswer{}, fmt.Errorf("%s: save: %w", sendUseCase, err)
	}
	err = mailer.Send(tx, core.MailMessage{To: owner, Subject: "Message from " + message.Name(),
		Text: fmt.Sprintf("%s <%s> wrote:\n\n%s\n", message.Name(), message.Email(), message.Text())})
	if errors.Is(err, core.ErrMailNotConfigured) {
		slog.ErrorContext(ctx, "message refused: email is not set up", "use_case", sendUseCase, "err", err)
		return inboxAnswer{}, mailNotSetUp.Err(err.Error())
	}
	if err != nil {
		return inboxAnswer{}, fmt.Errorf("%s: queue the email: %w", sendUseCase, err)
	}
	return readInbox(tx, bounds)
}
