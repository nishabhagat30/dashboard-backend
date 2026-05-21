-- Core leads table — one row per person captured at an event
CREATE TABLE IF NOT EXISTS Leads (
    lead_id       UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    event_id      UUID NOT NULL,
    company_id    UUID NOT NULL,
    captured_by   UUID NOT NULL,          -- event.user who captured
    location_id   UUID DEFAULT NULL,

    -- Visitor info (filled manually or parsed from card/QR)
    visitor_name  VARCHAR(255) DEFAULT NULL,
    visitor_email VARCHAR(255) DEFAULT NULL,
    visitor_phone VARCHAR(20)  DEFAULT NULL,
    visitor_company VARCHAR(255) DEFAULT NULL,
    visitor_designation VARCHAR(255) DEFAULT NULL,

    -- How was the lead captured
    source        LeadSourceType NOT NULL DEFAULT 'MANUAL',

    -- Raw data storage (URLs / transcription / decoded QR)
    raw_data      TEXT DEFAULT NULL,

    -- Supabase storage file references
    voice_note_url      TEXT DEFAULT NULL,
    visiting_card_url   TEXT DEFAULT NULL,
    qr_image_url        TEXT DEFAULT NULL,

    -- Geo at capture time
    capture_latitude  DOUBLE PRECISION DEFAULT NULL,
    capture_longitude DOUBLE PRECISION DEFAULT NULL,

    notes         TEXT DEFAULT NULL,
    is_deleted    BOOLEAN NOT NULL DEFAULT FALSE,
    deleted_at    TIMESTAMP DEFAULT NULL,
    created_at    TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at    TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT fk_lead_event    FOREIGN KEY (event_id)    REFERENCES Events(event_id) ON DELETE CASCADE,
    CONSTRAINT fk_lead_company  FOREIGN KEY (company_id)  REFERENCES Companies(company_id) ON DELETE CASCADE,
    CONSTRAINT fk_lead_user     FOREIGN KEY (captured_by) REFERENCES Users(user_id),
    CONSTRAINT fk_lead_location FOREIGN KEY (location_id) REFERENCES Locations(location_id) ON DELETE SET NULL
);

DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM pg_trigger WHERE tgname = 'update_lead_timestamp'
    ) THEN
        CREATE TRIGGER update_lead_timestamp
        BEFORE UPDATE ON Leads
        FOR EACH ROW EXECUTE FUNCTION update_timestamp();
    END IF;
END;
$$;

-- Indexes for dashboard analytics
CREATE INDEX IF NOT EXISTS idx_leads_event_id    ON Leads(event_id);
CREATE INDEX IF NOT EXISTS idx_leads_company_id  ON Leads(company_id);
CREATE INDEX IF NOT EXISTS idx_leads_captured_by ON Leads(captured_by);
CREATE INDEX IF NOT EXISTS idx_leads_location_id ON Leads(location_id);
CREATE INDEX IF NOT EXISTS idx_leads_source      ON Leads(source);
CREATE INDEX IF NOT EXISTS idx_leads_created_at  ON Leads(created_at);
