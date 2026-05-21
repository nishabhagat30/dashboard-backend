CREATE EXTENSION IF NOT EXISTS pgcrypto;

-- Enums
CREATE TYPE RoleNames AS ENUM (
    'super.admin',
    'event.admin',
    'event.user'
);

CREATE TYPE LeadSourceType AS ENUM (
    'QR_SCAN',
    'VOICE_NOTE',
    'VISITING_CARD',
    'MANUAL'
);

CREATE TYPE EventStatus AS ENUM (
    'UPCOMING',
    'ONGOING',
    'COMPLETED',
    'CANCELLED'
);

CREATE TYPE LanguagePreferences AS ENUM (
    'EN',
    'HI'
);

-- Auto-update timestamp function
CREATE OR REPLACE FUNCTION update_timestamp()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ LANGUAGE 'plpgsql';
