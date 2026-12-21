// Package rules holds the portfolio's rules on saving records.
package rules

import (
	"context"

	"github.com/chaanto/e-profile/portfolio/resources"
	"github.com/chaanto/plaguin/sdk/core"
)

// All is the app's rules, in the order they run. Every rule runs inside the write's transaction.
var All = []core.Rule{
	resources.Roles.Saving(storeEmptyRoleLists),
	resources.RoleProjects.Saving(storeEmptyProjectItems),
	resources.SkillGroups.Saving(storeEmptySkillSets),
	resources.Profiles.Saving(storeEmptyProfileLists),
}

// The list columns are NOT NULL, so a list a client leaves out is stored as [] rather than JSON
// null, and the site reads every list without a null check.

func storeEmptyRoleLists(_ context.Context, ch core.Change[resources.Role]) (core.Change[resources.Role], error) {
	r := &ch.Record
	r.Stack, r.HighlightsEn, r.HighlightsJa, r.CVBulletsEn = orEmpty(r.Stack), orEmpty(r.HighlightsEn), orEmpty(r.HighlightsJa), orEmpty(r.CVBulletsEn)
	return ch, nil
}

func storeEmptyProjectItems(_ context.Context, ch core.Change[resources.RoleProject]) (core.Change[resources.RoleProject], error) {
	ch.Record.Items = orEmpty(ch.Record.Items)
	return ch, nil
}

func storeEmptySkillSets(_ context.Context, ch core.Change[resources.SkillGroup]) (core.Change[resources.SkillGroup], error) {
	ch.Record.Sets = orEmpty(ch.Record.Sets)
	return ch, nil
}

func storeEmptyProfileLists(_ context.Context, ch core.Change[resources.Profile]) (core.Change[resources.Profile], error) {
	p := &ch.Record
	p.Languages, p.CVSkillLinesEn, p.StrengthsJa = orEmpty(p.Languages), orEmpty(p.CVSkillLinesEn), orEmpty(p.StrengthsJa)
	p.SkillLevelsJa, p.SelfPRJa = orEmpty(p.SkillLevelsJa), orEmpty(p.SelfPRJa)
	return ch, nil
}

func orEmpty[T any](list []T) []T {
	if list == nil {
		return []T{}
	}
	return list
}
