CREATE TYPE question_type AS ENUM ('single_answer','multiple_answer','true_false','matching','ordering');
CREATE TYPE question_difficulty AS ENUM ('easy','medium','hard');
CREATE TYPE question_status AS ENUM ('active','archived');

CREATE TABLE question_categories (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  parent_id uuid REFERENCES question_categories(id) ON DELETE RESTRICT,
  slug text NOT NULL UNIQUE,
  name_ar text NOT NULL,
  name_en text NOT NULL DEFAULT '',
  name_id text NOT NULL DEFAULT '',
  is_active boolean NOT NULL DEFAULT true,
  created_by uuid NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT category_not_self_parent CHECK (parent_id IS NULL OR parent_id <> id),
  CONSTRAINT category_slug_format CHECK (slug ~ '^[a-z0-9]+(?:-[a-z0-9]+)*$')
);

CREATE TABLE questions (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  category_id uuid NOT NULL REFERENCES question_categories(id) ON DELETE RESTRICT,
  type question_type NOT NULL,
  difficulty question_difficulty NOT NULL,
  status question_status NOT NULL DEFAULT 'active',
  language varchar(5) NOT NULL DEFAULT 'ar',
  stem text NOT NULL,
  stem_image_url text,
  explanation text NOT NULL DEFAULT '',
  weight numeric(8,2) NOT NULL DEFAULT 1,
  options jsonb NOT NULL,
  created_by uuid NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
  updated_by uuid NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
  source_question_id uuid REFERENCES questions(id) ON DELETE SET NULL,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  archived_at timestamptz,
  CONSTRAINT question_language_supported CHECK (language IN ('ar','en','id')),
  CONSTRAINT question_stem_not_blank CHECK (length(trim(stem)) > 0),
  CONSTRAINT question_weight_positive CHECK (weight > 0),
  CONSTRAINT question_options_array CHECK (jsonb_typeof(options) = 'array')
);

CREATE INDEX question_categories_parent_idx ON question_categories(parent_id);
CREATE INDEX questions_category_status_idx ON questions(category_id,status);
CREATE INDEX questions_creator_created_idx ON questions(created_by,created_at DESC);
CREATE INDEX questions_filter_idx ON questions(type,difficulty,status);
CREATE INDEX questions_search_idx ON questions USING gin (to_tsvector('simple',stem));

