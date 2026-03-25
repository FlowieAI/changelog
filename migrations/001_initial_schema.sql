-- Create changelogs table
CREATE TABLE IF NOT EXISTS changelogs (
    id UUID PRIMARY KEY,
    title VARCHAR(255) NOT NULL,
    description TEXT NOT NULL,
    images JSONB DEFAULT '[]'::jsonb,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW()
);

-- Create changelog_seen table (junction table for many-to-many relationship)
CREATE TABLE IF NOT EXISTS changelog_seen (
    changelog_id UUID NOT NULL REFERENCES changelogs(id) ON DELETE CASCADE,
    user_uuid UUID NOT NULL,
    seen_at TIMESTAMP NOT NULL DEFAULT NOW(),
    PRIMARY KEY (changelog_id, user_uuid)
);

-- Create indexes for better query performance
CREATE INDEX IF NOT EXISTS idx_changelogs_created_at ON changelogs(created_at DESC);
CREATE INDEX IF NOT EXISTS idx_changelog_seen_user_uuid ON changelog_seen(user_uuid);
CREATE INDEX IF NOT EXISTS idx_changelog_seen_seen_at ON changelog_seen(seen_at DESC);
