// Package portfolio holds Charlie's portfolio content in English and Japanese: the site's server
// reads it with a backend key, and Charlie edits it in the backoffice.
package portfolio

import (
	"embed"
	"slices"

	"github.com/chaanto/e-profile/portfolio/demo"
	"github.com/chaanto/e-profile/portfolio/resources"
	"github.com/chaanto/e-profile/portfolio/rules"
	"github.com/chaanto/plaguin/sdk/core"
)

//go:embed plaguin.app.yaml
var specification []byte

//go:embed migrations/*.sql
var migrations embed.FS

func init() {
	// The site's server reads every content list with a backend key, once an admin switches each
	// on in Settings › API keys. The key is granted reads only.
	resources.Roles.InClientAPI()
	resources.RoleProjects.InClientAPI()
	resources.Events.InClientAPI()
	resources.Cards.InClientAPI()
	resources.SkillGroups.InClientAPI()
	resources.Certificates.InClientAPI()
	resources.Profiles.InClientAPI()
	core.RegisterApp(core.App{
		Specification: specification,
		DefaultGrants: defaultGrants,
		Permissions:   messagingPermissions,
		Sensitive:     messagingSensitive,
		Settings:      messagingSettings,
		Migrations:    migrations,
		Resources: slices.Concat([]core.AnyResource{resources.Roles, resources.RoleProjects, resources.Events, resources.Cards,
			resources.SkillGroups, resources.Certificates, resources.Profiles}, messagingResources),
		Routes: messagingRoutes,
		Rules:  slices.Concat(rules.All, messagingRules),
		Demo:   func(d *core.Demo) error { return demo.Load(d) },
	})
}
