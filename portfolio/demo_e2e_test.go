package portfolio_test

import (
	"fmt"
	"net/http"
	"slices"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/chaanto/e-profile/portfolio/demo"
	"github.com/chaanto/plaguin/sdk/e2etest"
)

// The demo content, taken from the prototype, loads through the app's API, and the site's backend
// key then lists the prototype's 5 roles.
func TestDemoContentLoadsAndBackendKeyListsItsRoles(t *testing.T) {
	// Given roles offered to the client API, and a backend key that may read them
	c := startPortfolio(t)
	offerToKeys(t, c, "portfolio.roles")
	key := backendKey(t, c, "portfolio.roles.read")
	before := roleTitlesForKey(t, c, key)

	// When the demo content loads
	if err := demo.Load(&adminPoster{t: t, client: c}); err != nil {
		t.Fatalf("load the demo content: %v", err)
	}

	// Then the key lists the prototype's 5 roles beside the roles there before
	want := append(before, "Software Engineer", "Freelance Full-stack Engineer", "Full-stack Engineer and Sub-leader",
		"Backend Developer", "Forward Deployed Engineer")
	slices.Sort(want)
	if got := roleTitlesForKey(t, c, key); !slices.Equal(got, want) {
		t.Errorf("roles the key lists = %q, want %q", got, want)
	}
}

// adminPoster posts as the signed-in test admin, as core.Demo posts as the first admin, and
// deletes what it created when the test ends.
type adminPoster struct {
	t      *testing.T
	client *e2etest.Client
}

func (p *adminPoster) Post(path string, body any) (uuid.UUID, error) {
	res := p.client.Do(http.MethodPost, "/portfolio"+path, body)
	if res.Status != http.StatusCreated {
		return uuid.Nil, fmt.Errorf("POST %s = %d: %s", path, res.Status, res.Body)
	}
	id := res.ID(p.t)
	p.t.Cleanup(func() { p.client.Do(http.MethodDelete, "/portfolio"+path+"/"+id, nil) }) // Last created, first deleted
	return uuid.Parse(id)
}

// offerToKeys switches resources on for API keys, as an admin does in Settings › API keys, and
// puts each switch back when the test ends.
func offerToKeys(t *testing.T, c *e2etest.Client, names ...string) {
	t.Helper()
	var before []struct {
		Name    string
		Exposed bool
	}
	c.Expect(http.MethodGet, "/core/api-exposure", nil, http.StatusOK).JSON(t, &before)
	t.Cleanup(func() {
		for _, x := range before {
			c.Do(http.MethodPut, "/core/api-exposure", map[string]any{"name": x.Name, "exposed": x.Exposed})
		}
	})
	for _, name := range names {
		c.Expect(http.MethodPut, "/core/api-exposure", map[string]any{"name": name, "exposed": true}, http.StatusNoContent)
	}
}

// backendKey is a new backend key holding permissions, as the site's server holds one. It is
// revoked when the test ends. Creating one needs the admin's two-step sign-in.
func backendKey(t *testing.T, c *e2etest.Client, permissions ...string) string {
	t.Helper()
	c.EnableMFA()
	var created struct{ ID, Key string }
	c.Expect(http.MethodPost, "/core/api-keys", map[string]any{"name": "Site " + time.Now().Format("150405.000"), "kind": "backend",
		"permissions": permissions}, http.StatusCreated).JSON(t, &created)
	t.Cleanup(func() { c.Do(http.MethodPost, "/core/api-keys/"+created.ID+"/revoke", nil) })
	return created.Key
}

// roleTitlesForKey is the English title of every role the key lists, sorted.
func roleTitlesForKey(t *testing.T, c *e2etest.Client, key string) []string {
	t.Helper()
	res := c.KeyRequest(http.MethodGet, "/v1/portfolio/roles", key, "", nil)
	if res.Status != http.StatusOK {
		t.Fatalf("GET /v1/portfolio/roles with the backend key = %d: %s", res.Status, res.Body)
	}
	var list struct {
		Items []struct {
			TitleEn string `json:"title_en"`
		}
	}
	res.JSON(t, &list)
	titles := []string{}
	for _, role := range list.Items {
		titles = append(titles, role.TitleEn)
	}
	slices.Sort(titles)
	return titles
}
