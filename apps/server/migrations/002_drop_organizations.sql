-- +goose Up
ALTER TABLE projects DROP CONSTRAINT IF EXISTS projects_org_id_name_key;
ALTER TABLE projects DROP COLUMN IF EXISTS org_id;
DROP TABLE IF EXISTS organizations;

-- +goose Down
CREATE TABLE organizations (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name       TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
ALTER TABLE projects ADD COLUMN org_id UUID REFERENCES organizations(id) ON DELETE CASCADE;
ALTER TABLE projects ADD CONSTRAINT projects_org_id_name_key UNIQUE(org_id, name);
