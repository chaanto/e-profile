package resources

import (
	"time"

	"github.com/chaanto/plaguin/sdk/core"
)

// Message is a guest's note from the site's contact form, kept as it arrived. No field is
// api:"write": only the send route adds one, and staff read them.
type Message struct {
	core.Base
	Name  string `json:"name"`
	Email string `json:"email"`
	Text  string `json:"text" label:"Message"`
	// NetworkAddress is where the guest sent from, which the hourly limit counts per address.
	NetworkAddress string `json:"network_address" label:"Network address"`
}

func (Message) TableName() string { return "portfolio.messages" }

// Messages lists newest first, since record IDs are UUIDv7 and a list without a sort orders by ID
// descending. /api/portfolio/messages, with permissions portfolio.messages.create, .read, .update
// and .delete; the send route replaces its create.
var Messages = core.NewResource[Message]("/messages")

// Photo is the one picture of Charlie the page and both CVs show. It is a plain table, not a
// resource: the photo routes upload and serve it as an image, never as JSON.
type Photo struct {
	Bytes       []byte    `json:"-"`
	ContentType string    `json:"content_type"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func (Photo) TableName() string { return "portfolio.photos" }
