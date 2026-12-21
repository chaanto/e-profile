-- +goose Up
-- Migrations only go forward: nothing runs a Down section. To change a table, add a new migration
-- that the previous release can still run against (add a column, backfill, then drop the old one
-- in a later release), so a rollback of the binary never needs a rollback of the schema.
-- Drafted from the structs by the SDK's migration drafter. No search indexes: each table holds 2 to
-- 19 rows.
CREATE TABLE portfolio.roles
(
  id UUID PRIMARY KEY,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  company_en TEXT NOT NULL DEFAULT '',
  company_ja TEXT NOT NULL DEFAULT '',
  title_en TEXT NOT NULL,
  title_ja TEXT NOT NULL,
  official_en TEXT NOT NULL DEFAULT '',
  official_ja TEXT NOT NULL DEFAULT '',
  place_en TEXT NOT NULL DEFAULT '',
  place_ja TEXT NOT NULL DEFAULT '',
  mode VARCHAR(6) NOT NULL DEFAULT '',
  start_month TEXT NOT NULL,
  end_month TEXT NOT NULL DEFAULT '',
  visible BOOLEAN NOT NULL DEFAULT FALSE,
  logo TEXT NOT NULL DEFAULT '',
  stack JSONB NOT NULL DEFAULT '[]',
  highlights_en JSONB NOT NULL DEFAULT '[]',
  highlights_ja JSONB NOT NULL DEFAULT '[]',
  cv_bullets_en JSONB NOT NULL DEFAULT '[]',
  cv_summary_ja TEXT NOT NULL DEFAULT '',
  business_ja TEXT NOT NULL DEFAULT ''
);

CREATE TABLE portfolio.role_projects
(
  id UUID PRIMARY KEY,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  role_id UUID NOT NULL REFERENCES portfolio.roles (id) ON DELETE CASCADE,
  from_month TEXT NOT NULL,
  to_month TEXT NOT NULL DEFAULT '',
  title TEXT NOT NULL DEFAULT '',
  items JSONB NOT NULL DEFAULT '[]',
  phases TEXT NOT NULL DEFAULT '',
  environment TEXT NOT NULL DEFAULT '',
  member_role TEXT NOT NULL DEFAULT ''
);

CREATE TABLE portfolio.events
(
  id UUID PRIMARY KEY,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  date TEXT NOT NULL DEFAULT '',
  kind VARCHAR(7) NOT NULL DEFAULT 'role',
  title_en TEXT NOT NULL DEFAULT '',
  title_ja TEXT NOT NULL DEFAULT '',
  sub_en TEXT NOT NULL DEFAULT '',
  sub_ja TEXT NOT NULL DEFAULT ''
);

CREATE TABLE portfolio.cards
(
  id UUID PRIMARY KEY,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  section VARCHAR(10) NOT NULL DEFAULT 'services',
  position BIGINT NOT NULL DEFAULT 0,
  icon TEXT NOT NULL DEFAULT '',
  title_en TEXT NOT NULL DEFAULT '',
  title_ja TEXT NOT NULL DEFAULT '',
  text_en TEXT NOT NULL DEFAULT '',
  text_ja TEXT NOT NULL DEFAULT ''
);

CREATE TABLE portfolio.skill_groups
(
  id UUID PRIMARY KEY,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  position BIGINT NOT NULL DEFAULT 0,
  span BIGINT NOT NULL DEFAULT 0,
  icon TEXT NOT NULL DEFAULT '',
  name_en TEXT NOT NULL DEFAULT '',
  name_ja TEXT NOT NULL DEFAULT '',
  sets JSONB NOT NULL DEFAULT '[]'
);

CREATE TABLE portfolio.certificates
(
  id UUID PRIMARY KEY,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  name TEXT NOT NULL DEFAULT '',
  issuer TEXT NOT NULL DEFAULT '',
  year BIGINT NOT NULL DEFAULT 0
);

CREATE TABLE portfolio.profile
(
  id UUID PRIMARY KEY,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  languages JSONB NOT NULL DEFAULT '[]',
  degree_name_en TEXT NOT NULL DEFAULT '',
  degree_name_ja TEXT NOT NULL DEFAULT '',
  school TEXT NOT NULL DEFAULT '',
  degree_years_en TEXT NOT NULL DEFAULT '',
  degree_years_ja TEXT NOT NULL DEFAULT '',
  gpa TEXT NOT NULL DEFAULT '',
  cv_summary_en TEXT NOT NULL DEFAULT '',
  cv_skill_lines_en JSONB NOT NULL DEFAULT '[]',
  strengths_ja JSONB NOT NULL DEFAULT '[]',
  skill_levels_ja JSONB NOT NULL DEFAULT '[]',
  self_pr_ja JSONB NOT NULL DEFAULT '[]'
);

-- The site reads one profile, so a second one is refused.
CREATE UNIQUE INDEX profile_one_row ON portfolio.profile ((true));
