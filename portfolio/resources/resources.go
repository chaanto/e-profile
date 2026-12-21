// Package resources holds the portfolio's content: what the site shows in English and Japanese,
// edited in the backoffice. Each text a guest reads in both languages is a pair of _en and _ja
// fields, since the SDK has no translated field type.
package resources

import (
	"github.com/google/uuid"

	"github.com/chaanto/plaguin/sdk/core"
)

// Months are written YYYY-MM, as the validate tag datetime=2006-01 checks: the page and both CVs
// read each one as a month to print periods and count the years of experience.

// Role is one job: Experience, Career and both CVs list it while it is visible.
type Role struct {
	core.Base
	CompanyEn    string   `json:"company_en" api:"write,sort,search" label:"Company (English)"`
	CompanyJa    string   `json:"company_ja" api:"write" label:"Company (Japanese)"`
	TitleEn      string   `json:"title_en" validate:"required" api:"write,sort,search" label:"Title (English)"`
	TitleJa      string   `json:"title_ja" validate:"required" api:"write" label:"Title (Japanese)"`
	OfficialEn   string   `json:"official_en" api:"write" label:"Official title (English)"`
	OfficialJa   string   `json:"official_ja" api:"write" label:"Official title (Japanese)"`
	PlaceEn      string   `json:"place_en" api:"write" label:"Place (English)"`
	PlaceJa      string   `json:"place_ja" api:"write" label:"Place (Japanese)"`
	Mode         string   `json:"mode" validate:"omitempty,oneof=hybrid remote onsite" api:"write,filter" label:"Work mode"` // The modes the page has a label for
	StartMonth   string   `json:"start_month" validate:"required,datetime=2006-01" api:"write,sort" label:"Start (YYYY-MM)"`
	EndMonth     string   `json:"end_month" validate:"omitempty,datetime=2006-01" api:"write,sort" label:"End (YYYY-MM, empty while current)"`
	Visible      bool     `json:"visible" api:"write,filter"`
	Logo         string   `json:"logo" api:"write" label:"Logo key"`
	Stack        []string `json:"stack" gorm:"serializer:json" api:"write" label:"Tools"`
	HighlightsEn []string `json:"highlights_en" gorm:"serializer:json" api:"write" label:"Highlights (English)"`
	HighlightsJa []string `json:"highlights_ja" gorm:"serializer:json" api:"write" label:"Highlights (Japanese)"`
	CVBulletsEn  []string `json:"cv_bullets_en" gorm:"serializer:json" api:"write" label:"CV bullets (English)"`
	// The Japanese CV has no bullets per role: it prints this line in its summary, the business
	// line under the company, then the role's projects.
	CVSummaryJa string `json:"cv_summary_ja" api:"write" label:"CV summary line (Japanese)"`
	BusinessJa  string `json:"business_ja" api:"write" label:"Business (Japanese)"`
}

func (Role) TableName() string { return "portfolio.roles" }

// RoleProject is one row of a role's project table in the Japanese CV.
type RoleProject struct {
	core.Base
	RoleID      uuid.UUID `json:"role_id" validate:"required" api:"write,filter" ref:"portfolio.roles" label:"Role"`
	FromMonth   string    `json:"from_month" validate:"required,datetime=2006-01" api:"write,sort" label:"From (YYYY-MM)"`
	ToMonth     string    `json:"to_month" validate:"omitempty,datetime=2006-01" api:"write" label:"To (YYYY-MM, empty while current)"`
	Title       string    `json:"title" api:"write,search"`
	Items       []string  `json:"items" gorm:"serializer:json" api:"write"`
	Phases      string    `json:"phases" api:"write"`
	Environment string    `json:"environment" api:"write"`
	MemberRole  string    `json:"member_role" api:"write" label:"Member role"`
}

func (RoleProject) TableName() string { return "portfolio.role_projects" }

// Event is one entry on the Career timeline.
type Event struct {
	core.Base
	Date    string `json:"date" api:"write,sort" label:"Date (YYYY or YYYY-MM)"`
	Kind    string `json:"kind" validate:"oneof=role promo project move learn" api:"write,filter"` // The kinds the timeline has an icon for
	TitleEn string `json:"title_en" api:"write,search" label:"Title (English)"`
	TitleJa string `json:"title_ja" api:"write" label:"Title (Japanese)"`
	SubEn   string `json:"sub_en" api:"write" label:"Text (English)"`
	SubJa   string `json:"sub_ja" api:"write" label:"Text (Japanese)"`
}

func (Event) TableName() string { return "portfolio.events" }

// Card is one card of the Services, Problems I've solved or How I work section.
type Card struct {
	core.Base
	Section  string `json:"section" validate:"oneof=services problems how_i_work" api:"write,filter"`
	Position int    `json:"position" api:"write,sort"`
	Icon     string `json:"icon" api:"write"`
	TitleEn  string `json:"title_en" api:"write,search" label:"Title (English)"`
	TitleJa  string `json:"title_ja" api:"write" label:"Title (Japanese)"`
	TextEn   string `json:"text_en" api:"write" label:"Text (English)"`
	TextJa   string `json:"text_ja" api:"write" label:"Text (Japanese)"`
}

func (Card) TableName() string { return "portfolio.cards" }

// SkillGroup is one card of the Skills section.
type SkillGroup struct {
	core.Base
	Position int        `json:"position" api:"write,sort"`
	Span     int        `json:"span" api:"write" label:"Columns"` // Grid columns the card spans
	Icon     string     `json:"icon" api:"write"`
	NameEn   string     `json:"name_en" api:"write,search" label:"Name (English)"`
	NameJa   string     `json:"name_ja" api:"write" label:"Name (Japanese)"`
	Sets     []SkillSet `json:"sets" gorm:"serializer:json" api:"write"`
}

func (SkillGroup) TableName() string { return "portfolio.skill_groups" }

// SkillSet is one labelled row of tools inside a skill group.
type SkillSet struct {
	LabelEn string   `json:"label_en"`
	LabelJa string   `json:"label_ja"`
	Tools   []string `json:"tools"`
}

// Certificate is one line of Certifications in both CVs.
type Certificate struct {
	core.Base
	Name   string `json:"name" api:"write,sort,search"`
	Issuer string `json:"issuer" api:"write"`
	Year   int    `json:"year" api:"write,sort"`
}

func (Certificate) TableName() string { return "portfolio.certificates" }

// Profile is the one record of facts about Charlie that no list holds: languages, degree and the
// CV texts that are not per role.
type Profile struct {
	core.Base
	Languages     []Language `json:"languages" gorm:"serializer:json" api:"write"`
	DegreeNameEn  string     `json:"degree_name_en" api:"write" label:"Degree (English)"`
	DegreeNameJa  string     `json:"degree_name_ja" api:"write" label:"Degree (Japanese)"`
	School        string     `json:"school" api:"write"`
	DegreeYearsEn string     `json:"degree_years_en" api:"write" label:"Degree years (English)"`
	DegreeYearsJa string     `json:"degree_years_ja" api:"write" label:"Degree years (Japanese)"`
	GPA           string     `json:"gpa" api:"write" label:"GPA"`
	// {years} stands for the years since the first visible role began, which the site fills in.
	CVSummaryEn    string            `json:"cv_summary_en" api:"write" label:"CV summary (English)"`
	CVSkillLinesEn []SkillLine       `json:"cv_skill_lines_en" gorm:"serializer:json" api:"write" label:"CV skill lines (English)"`
	StrengthsJa    []string          `json:"strengths_ja" gorm:"serializer:json" api:"write" label:"Strengths (Japanese)"`
	SkillLevelsJa  []SkillLevelGroup `json:"skill_levels_ja" gorm:"serializer:json" api:"write" label:"Skill levels (Japanese)"`
	SelfPRJa       []SelfPR          `json:"self_pr_ja" gorm:"serializer:json" api:"write" label:"Self-PR (Japanese)"`
}

func (Profile) TableName() string { return "portfolio.profile" }

// Language is one language Charlie speaks. Score is the level shown as dots, 1 to 5.
type Language struct {
	Code    string `json:"code"`
	Hello   string `json:"hello"`
	NameEn  string `json:"name_en"`
	NameJa  string `json:"name_ja"`
	LevelEn string `json:"level_en"`
	LevelJa string `json:"level_ja"`
	Score   int    `json:"score"`
}

// SkillLine is one line of the English CV's Skills: a label with tools, or a label with text.
type SkillLine struct {
	Label string   `json:"label"`
	Tools []string `json:"tools"`
	Text  string   `json:"text"`
}

// SkillLevelGroup is one group of the Japanese CV's skill table.
type SkillLevelGroup struct {
	Group string       `json:"group"`
	Rows  []SkillLevel `json:"rows"`
}

// SkillLevel is one tool and what Charlie has done with it.
type SkillLevel struct {
	Tool  string `json:"tool"`
	Level string `json:"level"`
}

// SelfPR is one heading and paragraph of the Japanese CV's self-PR.
type SelfPR struct {
	Heading string `json:"heading"`
	Text    string `json:"text"`
}

// Paths are under the app: Roles is /api/portfolio/roles, with permissions portfolio.roles.create,
// .read, .update and .delete.
var (
	Roles        = core.NewResource[Role]("/roles")
	RoleProjects = core.NewResource[RoleProject]("/role_projects")
	Events       = core.NewResource[Event]("/events")
	Cards        = core.NewResource[Card]("/cards")
	SkillGroups  = core.NewResource[SkillGroup]("/skill_groups")
	Certificates = core.NewResource[Certificate]("/certificates")
	Profiles     = core.NewResource[Profile]("/profile") // One record: the profile_one_row index refuses a second
)
