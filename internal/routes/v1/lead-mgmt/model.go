package leadmgmt

import "github.com/jackc/pgx/v5/pgtype"

// CreateLeadRequest is used for all lead capture types.
// Populate only the fields relevant to the source type.
type CreateLeadRequest struct {
	EventID            pgtype.UUID `json:"event_id"            validate:"required"`
	LocationID         pgtype.UUID `json:"location_id"`
	VisitorName        string      `json:"visitor_name"`
	VisitorEmail       string      `json:"visitor_email"       validate:"omitempty,email"`
	VisitorPhone       string      `json:"visitor_phone"`
	VisitorCompany     string      `json:"visitor_company"`
	VisitorDesignation string      `json:"visitor_designation"`
	Source             string      `json:"source"              validate:"required,oneof=QR_SCAN VOICE_NOTE VISITING_CARD MANUAL"`
	RawData            string      `json:"raw_data"`           // decoded QR text / transcription
	VoiceNoteURL       string      `json:"voice_note_url"`     // set after Supabase upload
	VisitingCardURL    string      `json:"visiting_card_url"`  // set after Supabase upload
	QrImageURL         string      `json:"qr_image_url"`       // set after Supabase upload
	CaptureLatitude    float64     `json:"capture_latitude"`
	CaptureLongitude   float64     `json:"capture_longitude"`
	Notes              string      `json:"notes"`
}

// UpdateLeadRequest allows editing visitor details only
type UpdateLeadRequest struct {
	VisitorName        string `json:"visitor_name"`
	VisitorEmail       string `json:"visitor_email"       validate:"omitempty,email"`
	VisitorPhone       string `json:"visitor_phone"`
	VisitorCompany     string `json:"visitor_company"`
	VisitorDesignation string `json:"visitor_designation"`
	Notes              string `json:"notes"`
}
