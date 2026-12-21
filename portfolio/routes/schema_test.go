package routes

import (
	"testing"

	"github.com/chaanto/e-profile/portfolio/resources"
	"github.com/chaanto/plaguin/sdk/core/schematest"
)

func TestMessagingSchema(t *testing.T) {
	// Given the migrated messages and photos tables
	db := schematest.Open(t)

	// When the Message and Photo structs are read against them
	// Then every field has a column of a matching type and nullability
	schematest.Check(t, db, &resources.Message{}, &resources.Photo{})
}
