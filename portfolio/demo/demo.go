// Package demo loads the portfolio's content into a fresh database. content.json was taken from
// the prototype page's own content on 17/12/2026, so the site starts with what the page showed.
package demo

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"

	"github.com/chaanto/e-profile/portfolio/resources"
)

//go:embed content.json
var contentJSON []byte

// Poster creates a record through the app's own API and answers its ID. In the server it is
// core.Demo, which posts as the first admin.
type Poster interface {
	Post(path string, body any) (uuid.UUID, error)
}

// content is content.json: each role with its rows of the Japanese CV's project table, then the
// other content resources.
type content struct {
	Roles        []roleWithProjects      `json:"roles"`
	Events       []resources.Event       `json:"events"`
	Cards        []resources.Card        `json:"cards"`
	SkillGroups  []resources.SkillGroup  `json:"skill_groups"`
	Certificates []resources.Certificate `json:"certificates"`
	Profile      resources.Profile       `json:"profile"`
}

type roleWithProjects struct {
	resources.Role
	Projects []resources.RoleProject `json:"projects"`
}

// Load posts every record of content.json, so each passes the same validation and audit as one
// typed in the backoffice.
func Load(p Poster) error {
	c, err := readContent()
	if err != nil {
		return err
	}
	for _, role := range c.Roles {
		if err := postRole(p, role); err != nil {
			return err
		}
	}
	if err := postAll(p, "/events", c.Events); err != nil {
		return err
	}
	if err := postAll(p, "/cards", c.Cards); err != nil {
		return err
	}
	if err := postAll(p, "/skill_groups", c.SkillGroups); err != nil {
		return err
	}
	if err := postAll(p, "/certificates", c.Certificates); err != nil {
		return err
	}
	return postAll(p, "/profile", []resources.Profile{c.Profile})
}

func readContent() (content, error) {
	var c content
	decoder := json.NewDecoder(bytes.NewReader(contentJSON))
	decoder.DisallowUnknownFields() // A key no field reads would drop that text without a word
	if err := decoder.Decode(&c); err != nil {
		return content{}, fmt.Errorf("read content.json: %w", err)
	}
	return c, nil
}

// postRole posts the role, then its projects under the ID the server gave it.
func postRole(p Poster, role roleWithProjects) error {
	id, err := p.Post("/roles", role.Role)
	if err != nil {
		return fmt.Errorf("role %q: %w", role.TitleEn, err)
	}
	for _, project := range role.Projects {
		project.RoleID = id
		if _, err := p.Post("/role_projects", project); err != nil {
			return fmt.Errorf("project %q of role %q: %w", project.Title, role.TitleEn, err)
		}
	}
	return nil
}

func postAll[T any](p Poster, path string, records []T) error {
	for i, record := range records {
		if _, err := p.Post(path, record); err != nil {
			return fmt.Errorf("record %d of %s: %w", i+1, path, err)
		}
	}
	return nil
}
