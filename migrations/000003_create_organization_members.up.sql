CREATE TABLE organisation_members (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    organisation_id UUID NOT NULL 
        REFERENCES organisations(id) ON DELETE CASCADE,
    user_id UUID NOT NULL 
        REFERENCES users(id) ON DELETE CASCADE,
    role VARCHAR(20) NOT NULL DEFAULT 'member'
        CHECK (role IN ('owner', 'admin', 'member')),
    joined_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    UNIQUE (organisation_id, user_id)
);

CREATE INDEX idx_organisation_members_user_id 
    ON organisation_members(user_id);

CREATE INDEX idx_organisation_members_organisation_id 
    ON organisation_members(organisation_id);