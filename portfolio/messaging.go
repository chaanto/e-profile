package portfolio

import (
	"context"
	"net/http"

	"github.com/chaanto/e-profile/portfolio/resources"
	"github.com/chaanto/e-profile/portfolio/routes"
	"github.com/chaanto/plaguin/sdk/core"
)

// Permissions of the contact form, the inbox state and the photo. The Messages resource adds
// portfolio.messages.create, .read, .update and .delete itself.
const (
	sendMessagesPermission = "portfolio.messages.send"
	readMessagesPermission = "portfolio.messages.read"
	readInboxPermission    = "portfolio.inbox.read"
	readPhotoPermission    = "portfolio.photo.read"
	updatePhotoPermission  = "portfolio.photo.update"
)

// messagingRoutes are the contact form, the inbox state and the photo. The site's server calls the
// ones offered InClientAPI with its backend key; the upload needs a signed-in session. The send
// shares the Messages resource's create path, so it replaces that route.
var messagingRoutes = []core.Route{
	{Method: http.MethodPost, Path: "/messages", Perm: sendMessagesPermission, Handler: routes.SendMessage, InClientAPI: true},
	{Method: http.MethodGet, Path: "/inbox", Perm: readInboxPermission, Handler: routes.InboxState, InClientAPI: true},
	{Method: http.MethodGet, Path: "/photo", Perm: readPhotoPermission, Handler: routes.ServePhoto, InClientAPI: true},
	{Method: http.MethodPost, Path: "/photo", Perm: updatePhotoPermission, Handler: routes.UploadPhoto},
}

// messagingResources is the Messages list staff read in the backoffice. It is not offered to API
// keys.
var messagingResources = []core.AnyResource{resources.Messages}

// messagingPermissions are the app's own, beyond the ones the Messages resource adds.
var messagingPermissions = []string{sendMessagesPermission, readInboxPermission, readPhotoPermission, updatePhotoPermission}

// messagingSensitive keeps guests' names, emails and texts away from every frontend key.
var messagingSensitive = []string{readMessagesPermission}

// messagingGrants lets managers read messages and change the photo. Admins hold every permission.
var messagingGrants = map[string][]string{
	"manager": {readMessagesPermission, readPhotoPermission, updatePhotoPermission},
}

// messagingSettings is where messages are emailed. Unset, the contact form refuses to send.
var messagingSettings = []core.Setting{{Key: routes.OwnerEmailSetting, Label: "Owner's email", Type: "string",
	Placeholder: "charlie@example.com", Description: "Each message from the site's contact form is emailed here."}}

// messagingRules keeps messages read-only for staff.
var messagingRules = []core.Rule{resources.Messages.Check(refuseMessageEdits)}

// refuseMessageEdits keeps each message as the guest sent it: staff read messages, and only the
// send route adds one, so an import or a delete is refused. An update passes because no field is
// writable, and the install check re-saves every record as an unchanged update.
func refuseMessageEdits(_ context.Context, change core.Change[resources.Message]) error {
	if change.Action == core.ActionUpdate {
		return nil
	}
	return core.Reject("Messages stay as guests sent them, so they can't be added or deleted here.").
		WithCode("portfolio.messages_read_only", nil)
}
