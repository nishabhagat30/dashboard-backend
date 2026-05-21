package leadmgmt

import (
	"github.com/gofiber/fiber/v2"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/youorg/event-backend/databases/sqlops"
	"github.com/youorg/event-backend/internal/gen/db"
	routeutils "github.com/youorg/event-backend/internal/routes/utils"
	l "github.com/youorg/event-backend/logger"
	"github.com/youorg/event-backend/storage"
)

func CreateLead(c *fiber.Ctx) error {
	var req CreateLeadRequest
	ctx, err := routeutils.SetupRoute(c, &req)
	if err != nil {
		return err
	}

	companyID, _ := ctx.Value(interface{}("companyID")).(pgtype.UUID)
	capturedBy, _ := ctx.Value(interface{}("userID")).(pgtype.UUID)

	source := db.LeadsourcetypeMANUAL
	switch req.Source {
	case "QR_SCAN":
		source = db.LeadsourcetypeQRSCAN
	case "VOICE_NOTE":
		source = db.LeadsourcetypeVOICENOTE
	case "VISITING_CARD":
		source = db.LeadsourcetypeVISITINGCARD
	}

	id, err := sqlops.Queries.CreateLead(ctx, db.CreateLeadParams{
		EventID:            req.EventID,
		CompanyID:          companyID,
		CapturedBy:         capturedBy,
		LocationID:         req.LocationID,
		VisitorName:        pgtype.Text{String: req.VisitorName, Valid: req.VisitorName != ""},
		VisitorEmail:       pgtype.Text{String: req.VisitorEmail, Valid: req.VisitorEmail != ""},
		VisitorPhone:       pgtype.Text{String: req.VisitorPhone, Valid: req.VisitorPhone != ""},
		VisitorCompany:     pgtype.Text{String: req.VisitorCompany, Valid: req.VisitorCompany != ""},
		VisitorDesignation: pgtype.Text{String: req.VisitorDesignation, Valid: req.VisitorDesignation != ""},
		Source:             source,
		RawData:            pgtype.Text{String: req.RawData, Valid: req.RawData != ""},
		VoiceNoteUrl:       pgtype.Text{String: req.VoiceNoteURL, Valid: req.VoiceNoteURL != ""},
		VisitingCardUrl:    pgtype.Text{String: req.VisitingCardURL, Valid: req.VisitingCardURL != ""},
		QrImageUrl:         pgtype.Text{String: req.QrImageURL, Valid: req.QrImageURL != ""},
		CaptureLatitude:    pgtype.Float8{Float64: req.CaptureLatitude, Valid: req.CaptureLatitude != 0},
		CaptureLongitude:   pgtype.Float8{Float64: req.CaptureLongitude, Valid: req.CaptureLongitude != 0},
		Notes:              pgtype.Text{String: req.Notes, Valid: req.Notes != ""},
	})
	if err != nil {
		l.SLogger.Errorf("CreateLead: %v", err)
		return routeutils.DefaultCustomStatusResponse(c, fiber.StatusInternalServerError, "Failed to create lead")
	}
	return routeutils.CreatedResponse(c, "Lead captured successfully", fiber.Map{"lead_id": id})
}

func GetLeadsByEvent(c *fiber.Ctx) error {
	ctx, err := routeutils.SetupRoute(c, nil)
	if err != nil {
		return err
	}
	var eventID pgtype.UUID
	if err = eventID.Scan(c.Params("event_id")); err != nil {
		return routeutils.DefaultCustomStatusResponse(c, fiber.StatusBadRequest, "Invalid event_id")
	}
	leads, err := sqlops.Queries.GetLeadsByEventID(ctx, eventID)
	if err != nil {
		return routeutils.DefaultCustomStatusResponse(c, fiber.StatusInternalServerError, "Failed to fetch leads")
	}
	return routeutils.SuccessResponse(c, "Leads fetched", leads)
}

func GetLeadsByCompany(c *fiber.Ctx) error {
	ctx, err := routeutils.SetupRoute(c, nil)
	if err != nil {
		return err
	}
	var compID pgtype.UUID
	if err = compID.Scan(c.Params("company_id")); err != nil {
		return routeutils.DefaultCustomStatusResponse(c, fiber.StatusBadRequest, "Invalid company_id")
	}
	leads, err := sqlops.Queries.GetLeadsByCompanyID(ctx, compID)
	if err != nil {
		return routeutils.DefaultCustomStatusResponse(c, fiber.StatusInternalServerError, "Failed to fetch leads")
	}
	return routeutils.SuccessResponse(c, "Leads fetched", leads)
}

func GetMyLeads(c *fiber.Ctx) error {
	ctx, err := routeutils.SetupRoute(c, nil)
	if err != nil {
		return err
	}
	userID, _ := ctx.Value(interface{}("userID")).(pgtype.UUID)
	leads, err := sqlops.Queries.GetLeadsByUserID(ctx, userID)
	if err != nil {
		return routeutils.DefaultCustomStatusResponse(c, fiber.StatusInternalServerError, "Failed to fetch leads")
	}
	return routeutils.SuccessResponse(c, "Your leads fetched", leads)
}

func GetLeadByID(c *fiber.Ctx) error {
	ctx, err := routeutils.SetupRoute(c, nil)
	if err != nil {
		return err
	}
	var leadID pgtype.UUID
	if err = leadID.Scan(c.Params("lead_id")); err != nil {
		return routeutils.DefaultCustomStatusResponse(c, fiber.StatusBadRequest, "Invalid lead_id")
	}
	lead, err := sqlops.Queries.GetLeadByID(ctx, leadID)
	if err != nil {
		return routeutils.DefaultCustomStatusResponse(c, fiber.StatusNotFound, "Lead not found")
	}
	return routeutils.SuccessResponse(c, "Lead fetched", lead)
}

func UpdateLead(c *fiber.Ctx) error {
	var req UpdateLeadRequest
	ctx, err := routeutils.SetupRoute(c, &req)
	if err != nil {
		return err
	}
	var leadID pgtype.UUID
	if err = leadID.Scan(c.Params("lead_id")); err != nil {
		return routeutils.DefaultCustomStatusResponse(c, fiber.StatusBadRequest, "Invalid lead_id")
	}
	if err = sqlops.Queries.UpdateLead(ctx, db.UpdateLeadParams{
		VisitorName:        pgtype.Text{String: req.VisitorName, Valid: req.VisitorName != ""},
		VisitorEmail:       pgtype.Text{String: req.VisitorEmail, Valid: req.VisitorEmail != ""},
		VisitorPhone:       pgtype.Text{String: req.VisitorPhone, Valid: req.VisitorPhone != ""},
		VisitorCompany:     pgtype.Text{String: req.VisitorCompany, Valid: req.VisitorCompany != ""},
		VisitorDesignation: pgtype.Text{String: req.VisitorDesignation, Valid: req.VisitorDesignation != ""},
		Notes:              pgtype.Text{String: req.Notes, Valid: req.Notes != ""},
		LeadID:             leadID,
	}); err != nil {
		return routeutils.DefaultCustomStatusResponse(c, fiber.StatusInternalServerError, "Failed to update lead")
	}
	return routeutils.SuccessResponse(c, "Lead updated", nil)
}

func DeleteLead(c *fiber.Ctx) error {
	ctx, err := routeutils.SetupRoute(c, nil)
	if err != nil {
		return err
	}
	var leadID pgtype.UUID
	if err = leadID.Scan(c.Params("lead_id")); err != nil {
		return routeutils.DefaultCustomStatusResponse(c, fiber.StatusBadRequest, "Invalid lead_id")
	}
	if err = sqlops.Queries.DeleteLead(ctx, leadID); err != nil {
		return routeutils.DefaultCustomStatusResponse(c, fiber.StatusInternalServerError, "Failed to delete lead")
	}
	return routeutils.SuccessResponse(c, "Lead deleted", nil)
}

// ─── Supabase File Upload Handlers ───────────────────────────────────────────
// These endpoints accept a multipart form file, upload to Supabase Storage,
// and return the public URL. The client then includes the URL in CreateLeadRequest.

func UploadVoiceNote(c *fiber.Ctx) error {
	return handleFileUpload(c, storage.FileTypeVoiceNote)
}

func UploadVisitingCard(c *fiber.Ctx) error {
	return handleFileUpload(c, storage.FileTypeVisitingCard)
}

func UploadQRImage(c *fiber.Ctx) error {
	return handleFileUpload(c, storage.FileTypeQRImage)
}

func handleFileUpload(c *fiber.Ctx, fileType storage.FileType) error {
	ctx := c.UserContext()
	companyID, _ := ctx.Value(interface{}("companyID")).(pgtype.UUID)

	// Parse the multipart form
	fileHeader, err := c.FormFile("file")
	if err != nil {
		return routeutils.DefaultCustomStatusResponse(c, fiber.StatusBadRequest, "No file provided")
	}

	// Read event_id from form
	eventIDStr := c.FormValue("event_id", "")

	f, err := fileHeader.Open()
	if err != nil {
		return routeutils.DefaultCustomStatusResponse(c, fiber.StatusInternalServerError, "Failed to read file")
	}
	defer f.Close()

	buf := make([]byte, fileHeader.Size)
	if _, err = f.Read(buf); err != nil {
		return routeutils.DefaultCustomStatusResponse(c, fiber.StatusInternalServerError, "Failed to read file data")
	}

	compIDStr := ""
	if companyID.Valid {
		compIDStr = pgtype.UUID(companyID).String()
	}

	result, err := storage.UploadFile(ctx, buf, fileHeader.Filename, fileType, compIDStr, eventIDStr)
	if err != nil {
		l.SLogger.Errorf("UploadFile (%s): %v", fileType, err)
		return routeutils.DefaultCustomStatusResponse(c, fiber.StatusInternalServerError, "Failed to upload file: "+err.Error())
	}

	return routeutils.SuccessResponse(c, "File uploaded successfully", fiber.Map{
		"public_url": result.PublicURL,
		"store_path": result.StorePath,
	})
}
