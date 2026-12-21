package portfolio

import (
	"testing"

	"github.com/chaanto/e-profile/portfolio/resources"
	"github.com/chaanto/plaguin/sdk/core/schematest"
)

func TestSchema(t *testing.T) {
	// Given the migrated portfolio tables
	db := schematest.Open(t)

	// When each content struct is read against its table
	// Then every field has a column of a matching type and nullability
	schematest.Check(t, db, &resources.Role{}, &resources.RoleProject{}, &resources.Event{}, &resources.Card{},
		&resources.SkillGroup{}, &resources.Certificate{}, &resources.Profile{})
}
