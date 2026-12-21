package portfolio_test

import (
	"encoding/json"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	_ "github.com/chaanto/e-profile/portfolio" // Registers the app with the engine
	"github.com/chaanto/plaguin/sdk/e2etest"
)

const (
	appID     = "portfolio"
	adminRole = "admin" // Core's role that holds every permission, as Charlie's account does
	// clockSlack covers the gap between the test's clock and the database's, which stamps the audit log.
	clockSlack = 2 * time.Second
)

// startPortfolio serves the app on the test database, signed in as a throwaway admin.
func startPortfolio(t *testing.T) *e2etest.Client {
	t.Helper()
	c := e2etest.Start(t)
	c.Ensure(appID)
	return c
}

// roleCount is how many roles the backoffice holds.
func roleCount(t *testing.T, c *e2etest.Client) int {
	t.Helper()
	var list struct{ Total int }
	c.Expect(http.MethodGet, "/portfolio/roles", nil, http.StatusOK).JSON(t, &list)
	return list.Total
}

// A role saved with no title is refused, naming the title, and the backoffice keeps its roles.
func TestRoleWithoutTitleIsRefusedNamingTheTitle(t *testing.T) {
	// Given the backoffice, signed in, with the roles it holds counted
	c := startPortfolio(t)
	before := roleCount(t, c)

	// When a new role is saved with empty titles, starting January 2027
	res := c.Do(http.MethodPost, "/portfolio/roles", map[string]any{"company_en": "Example Co", "title_en": "", "title_ja": "", "start_month": "2027-01"})
	if res.Status == http.StatusCreated {
		t.Cleanup(func() { c.Do(http.MethodDelete, "/portfolio/roles/"+res.ID(t), nil) })
	}

	// Then it is refused with an error on each title, and no role was added
	var refusal struct {
		Fields map[string]string `json:"fields"`
	}
	_ = json.Unmarshal(res.Body, &refusal) // A 201 has no fields; the status check below reports it
	if res.Status != http.StatusBadRequest || refusal.Fields["title_en"] == "" || refusal.Fields["title_ja"] == "" {
		t.Errorf("save without a title = %d %s, want 400 naming title_en and title_ja", res.Status, res.Body)
	}
	if after := roleCount(t, c); after != before {
		t.Errorf("roles after the refused save = %d, want %d", after, before)
	}
}

// Changing a role's English CV bullet leaves an audit entry naming who changed it and when.
func TestRoleCVBulletChangeIsAuditedWithActorAndTime(t *testing.T) {
	// Given Charlie signed in as an admin, and a Terra role with one English CV bullet
	c := startPortfolio(t)
	charlie := c.SignIn(adminRole)
	role := map[string]any{"company_en": "Terra Charge", "title_en": "Software Engineer", "title_ja": "ソフトウェアエンジニア",
		"start_month": "2026-05", "visible": true, "cv_bullets_en": []string{"Built backend APIs for the EV charging app"}}
	id := charlie.Expect(http.MethodPost, "/portfolio/roles", role, http.StatusCreated).ID(t)
	t.Cleanup(func() { c.Do(http.MethodDelete, "/portfolio/roles/"+id, nil) })

	// When Charlie changes the bullet
	const newBullet = "Built the charger reports page"
	role["cv_bullets_en"] = []string{newBullet}
	changedFrom := time.Now()
	charlie.Expect(http.MethodPut, "/portfolio/roles/"+id, role, http.StatusOK)
	changedBy := time.Now()

	// Then the audit log shows the new bullet, changed by Charlie, at the time of the change
	var audit struct {
		Items []auditEntry
	}
	c.Expect(http.MethodGet, "/core/audit?q="+id, nil, http.StatusOK).JSON(t, &audit) // The role's entries: its create, then the change
	updates := slices.DeleteFunc(audit.Items, func(e auditEntry) bool { return e.Action != "portfolio.roles.update" })
	if len(updates) != 1 {
		t.Fatalf("audit entries for the change = %d, want 1: %+v", len(updates), audit.Items)
	}
	entry := updates[0]
	if entry.ActorID == nil || *entry.ActorID != charlie.UserID.String() {
		t.Errorf("audit actor = %v, want Charlie %s", entry.ActorID, charlie.UserID)
	}
	if entry.CreatedAt.Before(changedFrom.Add(-clockSlack)) || entry.CreatedAt.After(changedBy.Add(clockSlack)) {
		t.Errorf("audit time = %s, want between %s and %s", entry.CreatedAt, changedFrom, changedBy)
	}
	if !strings.Contains(string(entry.Detail), newBullet) {
		t.Errorf("audit detail = %s, want the new bullet %q", entry.Detail, newBullet)
	}
}

// auditEntry is one row of the audit log as the admin API lists it.
type auditEntry struct {
	Action    string          `json:"action"`
	ActorID   *string         `json:"actor_id"`
	CreatedAt time.Time       `json:"created_at"`
	Detail    json.RawMessage `json:"detail"`
}

// The site reads one profile, so a second one is refused and the first stays the only one.
func TestSecondProfileIsRefused(t *testing.T) {
	// Given a saved profile
	c := startPortfolio(t)
	first := c.Expect(http.MethodPost, "/portfolio/profile", map[string]any{"school": "Universitas Internasional Batam"}, http.StatusCreated).ID(t)
	t.Cleanup(func() { c.Do(http.MethodDelete, "/portfolio/profile/"+first, nil) })

	// When a second profile is saved
	res := c.Do(http.MethodPost, "/portfolio/profile", map[string]any{"school": "Another school"})
	if res.Status == http.StatusCreated {
		t.Cleanup(func() { c.Do(http.MethodDelete, "/portfolio/profile/"+res.ID(t), nil) })
	}

	// Then it is refused, and one profile remains
	if res.Status != http.StatusConflict {
		t.Errorf("second profile = %d %s, want 409", res.Status, res.Body)
	}
	var list struct{ Total int }
	c.Expect(http.MethodGet, "/portfolio/profile", nil, http.StatusOK).JSON(t, &list)
	if list.Total != 1 {
		t.Errorf("profiles = %d, want 1", list.Total)
	}
}

// A content record saved with its lists left out keeps each list as [], so the site reads every
// list without a null check.
func TestContentSavedWithoutListsKeepsEmptyLists(t *testing.T) {
	c := startPortfolio(t)
	role := c.Expect(http.MethodPost, "/portfolio/roles", map[string]any{"title_en": "Engineer", "title_ja": "エンジニア", "start_month": "2027-01"}, http.StatusCreated).ID(t)
	t.Cleanup(func() { c.Do(http.MethodDelete, "/portfolio/roles/"+role, nil) })
	for _, tc := range []struct {
		scenario string
		path     string
		body     map[string]any
		lists    []string
	}{
		{scenario: "a role keeps its tools, highlights and CV bullets", path: "/portfolio/roles",
			body:  map[string]any{"title_en": "Engineer", "title_ja": "エンジニア", "start_month": "2027-01"},
			lists: []string{"stack", "highlights_en", "highlights_ja", "cv_bullets_en"}},
		{scenario: "a role project keeps its items", path: "/portfolio/role_projects",
			body: map[string]any{"role_id": role, "from_month": "2027-01"}, lists: []string{"items"}},
		{scenario: "a skill group keeps its sets", path: "/portfolio/skill_groups",
			body: map[string]any{"name_en": "Backend"}, lists: []string{"sets"}},
		{scenario: "a profile keeps its languages and CV lists", path: "/portfolio/profile",
			body:  map[string]any{"school": "Universitas Internasional Batam"},
			lists: []string{"languages", "cv_skill_lines_en", "strengths_ja", "skill_levels_ja", "self_pr_ja"}},
	} {
		t.Run(tc.scenario, func(t *testing.T) {
			// Given the backoffice, signed in, started above

			// When the record is saved without its lists
			res := c.Do(http.MethodPost, tc.path, tc.body)
			if res.Status != http.StatusCreated {
				t.Fatalf("save = %d %s, want 201", res.Status, res.Body)
			}
			id := res.ID(t)
			t.Cleanup(func() { c.Do(http.MethodDelete, tc.path+"/"+id, nil) })

			// Then reading it back gives each list as []
			var record map[string]json.RawMessage
			c.Do(http.MethodGet, tc.path+"/"+id, nil).JSON(t, &record)
			for _, key := range tc.lists {
				if string(record[key]) != "[]" {
					t.Errorf("%s = %s, want []", key, record[key])
				}
			}
		})
	}
}
