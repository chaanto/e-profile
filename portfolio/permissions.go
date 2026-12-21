package portfolio

// contentResources are the permission prefixes of the content resources: each adds its own
// create, read, update and delete permissions.
var contentResources = []string{"portfolio.roles", "portfolio.role_projects", "portfolio.events",
	"portfolio.cards", "portfolio.skill_groups", "portfolio.certificates", "portfolio.profile"}

// defaultGrants gives each role its permissions when the app is installed: managers edit the
// content, read messages and change the photo; members read the content.
var defaultGrants = map[string][]string{
	"manager": append(grantsOn(contentResources, "create", "read", "update", "delete"), messagingManagerGrants...),
	"member":  grantsOn(contentResources, "read"),
}

// grantsOn is every action on every resource prefix, e.g. portfolio.roles.read.
func grantsOn(prefixes []string, actions ...string) []string {
	var out []string
	for _, prefix := range prefixes {
		for _, action := range actions {
			out = append(out, prefix+"."+action)
		}
	}
	return out
}
