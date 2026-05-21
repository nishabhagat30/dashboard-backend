CREATE TABLE IF NOT EXISTS Events (
    event_id     UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    company_id   UUID NOT NULL,
    location_id  UUID DEFAULT NULL,
    event_name   VARCHAR(255) NOT NULL,
    description  TEXT DEFAULT NULL,
    event_date   DATE NOT NULL,
    start_time   TIME DEFAULT NULL,
    end_time     TIME DEFAULT NULL,
    venue        TEXT DEFAULT NULL,
    city         VARCHAR(100) DEFAULT NULL,
    state        VARCHAR(100) DEFAULT NULL,
    country      VARCHAR(100) DEFAULT NULL,
    latitude     DOUBLE PRECISION DEFAULT NULL,
    longitude    DOUBLE PRECISION DEFAULT NULL,
    status       EventStatus NOT NULL DEFAULT 'UPCOMING',
    banner_image TEXT DEFAULT NULL,
    created_by   UUID NOT NULL,
    is_deleted   BOOLEAN NOT NULL DEFAULT FALSE,
    deleted_at   TIMESTAMP DEFAULT NULL,
    created_at   TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at   TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT fk_event_company  FOREIGN KEY (company_id)  REFERENCES Companies(company_id) ON DELETE CASCADE,
    CONSTRAINT fk_event_location FOREIGN KEY (location_id) REFERENCES Locations(location_id) ON DELETE SET NULL,
    CONSTRAINT fk_event_creator  FOREIGN KEY (created_by)  REFERENCES Users(user_id)
);

DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM pg_trigger WHERE tgname = 'update_event_timestamp'
    ) THEN
        CREATE TRIGGER update_event_timestamp
        BEFORE UPDATE ON Events
        FOR EACH ROW EXECUTE FUNCTION update_timestamp();
    END IF;
END;
$$;

-- Event Assignments: which users are assigned to which events
CREATE TABLE IF NOT EXISTS EventAssignments (
    assignment_id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    event_id      UUID NOT NULL,
    user_id       UUID NOT NULL,
    assigned_by   UUID NOT NULL,
    created_at    TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT uq_event_user        UNIQUE (event_id, user_id),
    CONSTRAINT fk_assignment_event  FOREIGN KEY (event_id)     REFERENCES Events(event_id) ON DELETE CASCADE,
    CONSTRAINT fk_assignment_user   FOREIGN KEY (user_id)      REFERENCES Users(user_id) ON DELETE CASCADE,
    CONSTRAINT fk_assignment_by     FOREIGN KEY (assigned_by)  REFERENCES Users(user_id)
);
