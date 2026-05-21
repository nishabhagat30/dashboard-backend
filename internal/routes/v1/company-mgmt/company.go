package companymgmt

import (
	"github.com/gofiber/fiber/v2"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/youorg/event-backend/databases/sqlops"
	"github.com/youorg/event-backend/internal/gen/db"
	routeutils "github.com/youorg/event-backend/internal/routes/utils"
	l "github.com/youorg/event-backend/logger"
)

// ─── Companies ────────────────────────────────────────────────────────────────

func GetAllCompanies(c *fiber.Ctx) error {
	ctx, err := routeutils.SetupRoute(c, nil)
	if err != nil {
		return err
	}
	companies, err := sqlops.Queries.GetAllCompanies(ctx)
	if err != nil {
		l.SLogger.Errorf("GetAllCompanies: %v", err)
		return routeutils.DefaultCustomStatusResponse(c, fiber.StatusInternalServerError, "Failed to fetch companies")
	}
	return routeutils.SuccessResponse(c, "Companies fetched", companies)
}

func GetCompanyByID(c *fiber.Ctx) error {
	ctx, err := routeutils.SetupRoute(c, nil)
	if err != nil {
		return err
	}
	var id pgtype.UUID
	if err = id.Scan(c.Params("company_id")); err != nil {
		return routeutils.DefaultCustomStatusResponse(c, fiber.StatusBadRequest, "Invalid company_id")
	}
	company, err := sqlops.Queries.GetCompanyByID(ctx, id)
	if err != nil {
		return routeutils.DefaultCustomStatusResponse(c, fiber.StatusNotFound, "Company not found")
	}
	return routeutils.SuccessResponse(c, "Company fetched", company)
}

func CreateCompany(c *fiber.Ctx) error {
	var req CreateCompanyRequest
	ctx, err := routeutils.SetupRoute(c, &req)
	if err != nil {
		return err
	}

	count, _ := sqlops.Queries.CheckCompanyNameExists(ctx, req.CompanyName)
	if count > 0 {
		return routeutils.DefaultCustomStatusResponse(c, fiber.StatusConflict, "Company name already exists")
	}

	params := db.CreateCompanyParams{
		CompanyName: req.CompanyName,
		DisplayName: req.DisplayName,
	}
	if req.CompanyLogo != "" {
		params.CompanyLogo = pgtype.Text{String: req.CompanyLogo, Valid: true}
	}
	if req.GstNumber != "" {
		params.GstNumber = pgtype.Text{String: req.GstNumber, Valid: true}
	}
	if req.Address != "" {
		params.Address = pgtype.Text{String: req.Address, Valid: true}
	}
	if req.ContactNo != "" {
		params.ContactNo = pgtype.Text{String: req.ContactNo, Valid: true}
	}
	if req.Website != "" {
		params.Website = pgtype.Text{String: req.Website, Valid: true}
	}

	id, err := sqlops.Queries.CreateCompany(ctx, params)
	if err != nil {
		l.SLogger.Errorf("CreateCompany: %v", err)
		return routeutils.DefaultCustomStatusResponse(c, fiber.StatusInternalServerError, "Failed to create company")
	}
	return routeutils.CreatedResponse(c, "Company created", fiber.Map{"company_id": id})
}

func UpdateCompany(c *fiber.Ctx) error {
	var req UpdateCompanyRequest
	ctx, err := routeutils.SetupRoute(c, &req)
	if err != nil {
		return err
	}
	var id pgtype.UUID
	if err = id.Scan(c.Params("company_id")); err != nil {
		return routeutils.DefaultCustomStatusResponse(c, fiber.StatusBadRequest, "Invalid company_id")
	}

	err = sqlops.Queries.UpdateCompany(ctx, db.UpdateCompanyParams{
		CompanyName: req.CompanyName,
		DisplayName: req.DisplayName,
		CompanyLogo: pgtype.Text{String: req.CompanyLogo, Valid: req.CompanyLogo != ""},
		GstNumber:   pgtype.Text{String: req.GstNumber, Valid: req.GstNumber != ""},
		Address:     pgtype.Text{String: req.Address, Valid: req.Address != ""},
		ContactNo:   pgtype.Text{String: req.ContactNo, Valid: req.ContactNo != ""},
		Website:     pgtype.Text{String: req.Website, Valid: req.Website != ""},
		CompanyID:   id,
	})
	if err != nil {
		l.SLogger.Errorf("UpdateCompany: %v", err)
		return routeutils.DefaultCustomStatusResponse(c, fiber.StatusInternalServerError, "Failed to update company")
	}
	return routeutils.SuccessResponse(c, "Company updated", nil)
}

func DeleteCompany(c *fiber.Ctx) error {
	ctx, err := routeutils.SetupRoute(c, nil)
	if err != nil {
		return err
	}
	var id pgtype.UUID
	if err = id.Scan(c.Params("company_id")); err != nil {
		return routeutils.DefaultCustomStatusResponse(c, fiber.StatusBadRequest, "Invalid company_id")
	}
	if err = sqlops.Queries.DeleteCompany(ctx, id); err != nil {
		return routeutils.DefaultCustomStatusResponse(c, fiber.StatusInternalServerError, "Failed to delete company")
	}
	return routeutils.SuccessResponse(c, "Company deleted", nil)
}

func UpdateCompanyStatus(c *fiber.Ctx) error {
	ctx, err := routeutils.SetupRoute(c, nil)
	if err != nil {
		return err
	}
	var id pgtype.UUID
	if err = id.Scan(c.Params("company_id")); err != nil {
		return routeutils.DefaultCustomStatusResponse(c, fiber.StatusBadRequest, "Invalid company_id")
	}
	var body struct {
		IsActive bool `json:"is_active"`
	}
	if err = c.BodyParser(&body); err != nil {
		return routeutils.DefaultCustomStatusResponse(c, fiber.StatusBadRequest, "Invalid request body")
	}
	if err = sqlops.Queries.UpdateCompanyStatus(ctx, db.UpdateCompanyStatusParams{
		IsActive:  body.IsActive,
		CompanyID: id,
	}); err != nil {
		return routeutils.DefaultCustomStatusResponse(c, fiber.StatusInternalServerError, "Failed to update status")
	}
	return routeutils.SuccessResponse(c, "Company status updated", nil)
}

// ─── Locations ────────────────────────────────────────────────────────────────

func GetLocationsByCompany(c *fiber.Ctx) error {
	ctx, err := routeutils.SetupRoute(c, nil)
	if err != nil {
		return err
	}
	var compID pgtype.UUID
	if err = compID.Scan(c.Params("company_id")); err != nil {
		return routeutils.DefaultCustomStatusResponse(c, fiber.StatusBadRequest, "Invalid company_id")
	}
	locations, err := sqlops.Queries.GetLocationsByCompanyID(ctx, compID)
	if err != nil {
		return routeutils.DefaultCustomStatusResponse(c, fiber.StatusInternalServerError, "Failed to fetch locations")
	}
	return routeutils.SuccessResponse(c, "Locations fetched", locations)
}

func GetLocationByID(c *fiber.Ctx) error {
	ctx, err := routeutils.SetupRoute(c, nil)
	if err != nil {
		return err
	}
	var locID pgtype.UUID
	if err = locID.Scan(c.Params("location_id")); err != nil {
		return routeutils.DefaultCustomStatusResponse(c, fiber.StatusBadRequest, "Invalid location_id")
	}
	loc, err := sqlops.Queries.GetLocationByID(ctx, locID)
	if err != nil {
		return routeutils.DefaultCustomStatusResponse(c, fiber.StatusNotFound, "Location not found")
	}
	return routeutils.SuccessResponse(c, "Location fetched", loc)
}

func CreateLocation(c *fiber.Ctx) error {
	var req CreateLocationRequest
	ctx, err := routeutils.SetupRoute(c, &req)
	if err != nil {
		return err
	}
	var compID pgtype.UUID
	if err = compID.Scan(c.Params("company_id")); err != nil {
		return routeutils.DefaultCustomStatusResponse(c, fiber.StatusBadRequest, "Invalid company_id")
	}

	id, err := sqlops.Queries.CreateLocation(ctx, db.CreateLocationParams{
		CompanyID:    compID,
		LocationName: req.LocationName,
		Address:      pgtype.Text{String: req.Address, Valid: req.Address != ""},
		City:         pgtype.Text{String: req.City, Valid: req.City != ""},
		State:        pgtype.Text{String: req.State, Valid: req.State != ""},
		Country:      pgtype.Text{String: req.Country, Valid: req.Country != ""},
		Pincode:      pgtype.Text{String: req.Pincode, Valid: req.Pincode != ""},
		Latitude:     pgtype.Float8{Float64: req.Latitude, Valid: req.Latitude != 0},
		Longitude:    pgtype.Float8{Float64: req.Longitude, Valid: req.Longitude != 0},
	})
	if err != nil {
		l.SLogger.Errorf("CreateLocation: %v", err)
		return routeutils.DefaultCustomStatusResponse(c, fiber.StatusInternalServerError, "Failed to create location")
	}
	return routeutils.CreatedResponse(c, "Location created", fiber.Map{"location_id": id})
}

func UpdateLocation(c *fiber.Ctx) error {
	var req UpdateLocationRequest
	ctx, err := routeutils.SetupRoute(c, &req)
	if err != nil {
		return err
	}
	var locID pgtype.UUID
	if err = locID.Scan(c.Params("location_id")); err != nil {
		return routeutils.DefaultCustomStatusResponse(c, fiber.StatusBadRequest, "Invalid location_id")
	}
	if err = sqlops.Queries.UpdateLocation(ctx, db.UpdateLocationParams{
		LocationName: req.LocationName,
		Address:      pgtype.Text{String: req.Address, Valid: req.Address != ""},
		City:         pgtype.Text{String: req.City, Valid: req.City != ""},
		State:        pgtype.Text{String: req.State, Valid: req.State != ""},
		Country:      pgtype.Text{String: req.Country, Valid: req.Country != ""},
		Pincode:      pgtype.Text{String: req.Pincode, Valid: req.Pincode != ""},
		Latitude:     pgtype.Float8{Float64: req.Latitude, Valid: req.Latitude != 0},
		Longitude:    pgtype.Float8{Float64: req.Longitude, Valid: req.Longitude != 0},
		LocationID:   locID,
	}); err != nil {
		return routeutils.DefaultCustomStatusResponse(c, fiber.StatusInternalServerError, "Failed to update location")
	}
	return routeutils.SuccessResponse(c, "Location updated", nil)
}

func DeleteLocation(c *fiber.Ctx) error {
	ctx, err := routeutils.SetupRoute(c, nil)
	if err != nil {
		return err
	}
	var locID pgtype.UUID
	if err = locID.Scan(c.Params("location_id")); err != nil {
		return routeutils.DefaultCustomStatusResponse(c, fiber.StatusBadRequest, "Invalid location_id")
	}
	if err = sqlops.Queries.DeleteLocation(ctx, locID); err != nil {
		return routeutils.DefaultCustomStatusResponse(c, fiber.StatusInternalServerError, "Failed to delete location")
	}
	return routeutils.SuccessResponse(c, "Location deleted", nil)
}
