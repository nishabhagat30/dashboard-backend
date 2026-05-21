package dashboardmgmt

import (
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/youorg/event-backend/databases/sqlops"
	"github.com/youorg/event-backend/internal/gen/db"
	routeutils "github.com/youorg/event-backend/internal/routes/utils"
	l "github.com/youorg/event-backend/logger"
)

// GetGlobalSummary — total companies / users / events / leads across all companies
func GetGlobalSummary(c *fiber.Ctx) error {
	ctx, err := routeutils.SetupRoute(c, nil)
	if err != nil {
		return err
	}
	summary, err := sqlops.Queries.GetDashboardSummary(ctx)
	if err != nil {
		l.SLogger.Errorf("GetDashboardSummary: %v", err)
		return routeutils.DefaultCustomStatusResponse(c, fiber.StatusInternalServerError, "Failed to fetch summary")
	}
	return routeutils.SuccessResponse(c, "Global summary fetched", summary)
}

// GetCompanySummary — users / events / leads for one company
func GetCompanySummary(c *fiber.Ctx) error {
	ctx, err := routeutils.SetupRoute(c, nil)
	if err != nil {
		return err
	}
	var compID pgtype.UUID
	if err = compID.Scan(c.Params("company_id")); err != nil {
		return routeutils.DefaultCustomStatusResponse(c, fiber.StatusBadRequest, "Invalid company_id")
	}
	summary, err := sqlops.Queries.GetDashboardSummaryByCompany(ctx, compID)
	if err != nil {
		return routeutils.DefaultCustomStatusResponse(c, fiber.StatusInternalServerError, "Failed to fetch company summary")
	}
	return routeutils.SuccessResponse(c, "Company summary fetched", summary)
}

// GetLeadCountPerEvent — event-wise visitor (lead) count
func GetLeadCountPerEvent(c *fiber.Ctx) error {
	ctx, err := routeutils.SetupRoute(c, nil)
	if err != nil {
		return err
	}
	var compID pgtype.UUID
	if err = compID.Scan(c.Params("company_id")); err != nil {
		return routeutils.DefaultCustomStatusResponse(c, fiber.StatusBadRequest, "Invalid company_id")
	}
	data, err := sqlops.Queries.GetLeadCountPerEvent(ctx, compID)
	if err != nil {
		return routeutils.DefaultCustomStatusResponse(c, fiber.StatusInternalServerError, "Failed to fetch event lead counts")
	}
	return routeutils.SuccessResponse(c, "Event-wise lead counts fetched", data)
}

// GetLeadCountPerLocation — location-wise lead analysis
func GetLeadCountPerLocation(c *fiber.Ctx) error {
	ctx, err := routeutils.SetupRoute(c, nil)
	if err != nil {
		return err
	}
	var compID pgtype.UUID
	if err = compID.Scan(c.Params("company_id")); err != nil {
		return routeutils.DefaultCustomStatusResponse(c, fiber.StatusBadRequest, "Invalid company_id")
	}
	data, err := sqlops.Queries.GetLeadCountPerLocation(ctx, compID)
	if err != nil {
		return routeutils.DefaultCustomStatusResponse(c, fiber.StatusInternalServerError, "Failed to fetch location lead counts")
	}
	return routeutils.SuccessResponse(c, "Location-wise lead counts fetched", data)
}

// GetLeadSourceBreakdown — QR / voice note / visiting card / manual split
func GetLeadSourceBreakdown(c *fiber.Ctx) error {
	ctx, err := routeutils.SetupRoute(c, nil)
	if err != nil {
		return err
	}
	var compID pgtype.UUID
	if err = compID.Scan(c.Params("company_id")); err != nil {
		return routeutils.DefaultCustomStatusResponse(c, fiber.StatusBadRequest, "Invalid company_id")
	}
	data, err := sqlops.Queries.GetLeadSourceBreakdown(ctx, compID)
	if err != nil {
		return routeutils.DefaultCustomStatusResponse(c, fiber.StatusInternalServerError, "Failed to fetch source breakdown")
	}
	return routeutils.SuccessResponse(c, "Lead source breakdown fetched", data)
}

// GetLeadsByDay — time-wise daily leads; accepts ?from=YYYY-MM-DD&to=YYYY-MM-DD
func GetLeadsByDay(c *fiber.Ctx) error {
	ctx, err := routeutils.SetupRoute(c, nil)
	if err != nil {
		return err
	}
	var compID pgtype.UUID
	if err = compID.Scan(c.Params("company_id")); err != nil {
		return routeutils.DefaultCustomStatusResponse(c, fiber.StatusBadRequest, "Invalid company_id")
	}

	fromStr := c.Query("from", time.Now().AddDate(0, -1, 0).Format("2006-01-02"))
	toStr := c.Query("to", time.Now().Format("2006-01-02"))

	from, err := time.Parse("2006-01-02", fromStr)
	if err != nil {
		return routeutils.DefaultCustomStatusResponse(c, fiber.StatusBadRequest, "Invalid 'from' date, use YYYY-MM-DD")
	}
	to, err := time.Parse("2006-01-02", toStr)
	if err != nil {
		return routeutils.DefaultCustomStatusResponse(c, fiber.StatusBadRequest, "Invalid 'to' date, use YYYY-MM-DD")
	}

	data, err := sqlops.Queries.GetLeadsByDay(ctx, db.GetLeadsByDayParams{
		CompanyID: compID,
		CreatedAt: pgtype.Timestamp{Time: from, Valid: true},
		CreatedAt_2: pgtype.Timestamp{Time: to.Add(24 * time.Hour), Valid: true},
	})
	if err != nil {
		return routeutils.DefaultCustomStatusResponse(c, fiber.StatusInternalServerError, "Failed to fetch daily leads")
	}
	return routeutils.SuccessResponse(c, "Daily lead counts fetched", data)
}

// GetLeadsByHourForEvent — hourly lead capture breakdown for a single event
func GetLeadsByHourForEvent(c *fiber.Ctx) error {
	ctx, err := routeutils.SetupRoute(c, nil)
	if err != nil {
		return err
	}
	var eventID pgtype.UUID
	if err = eventID.Scan(c.Params("event_id")); err != nil {
		return routeutils.DefaultCustomStatusResponse(c, fiber.StatusBadRequest, "Invalid event_id")
	}
	data, err := sqlops.Queries.GetLeadsByHourForEvent(ctx, eventID)
	if err != nil {
		return routeutils.DefaultCustomStatusResponse(c, fiber.StatusInternalServerError, "Failed to fetch hourly leads")
	}
	return routeutils.SuccessResponse(c, "Hourly lead counts fetched", data)
}

// GetTopEventsByLeads — top N events ranked by lead count; accepts ?limit=10
func GetTopEventsByLeads(c *fiber.Ctx) error {
	ctx, err := routeutils.SetupRoute(c, nil)
	if err != nil {
		return err
	}
	var compID pgtype.UUID
	if err = compID.Scan(c.Params("company_id")); err != nil {
		return routeutils.DefaultCustomStatusResponse(c, fiber.StatusBadRequest, "Invalid company_id")
	}
	limit := int32(10)
	if l := c.QueryInt("limit", 10); l > 0 && l <= 100 {
		limit = int32(l)
	}
	data, err := sqlops.Queries.GetTopEventsByLeads(ctx, db.GetTopEventsByLeadsParams{
		CompanyID: compID,
		Limit:     limit,
	})
	if err != nil {
		return routeutils.DefaultCustomStatusResponse(c, fiber.StatusInternalServerError, "Failed to fetch top events")
	}
	return routeutils.SuccessResponse(c, "Top events by leads fetched", data)
}

// GetLeadCountPerUser — user productivity: leads captured per user
func GetLeadCountPerUser(c *fiber.Ctx) error {
	ctx, err := routeutils.SetupRoute(c, nil)
	if err != nil {
		return err
	}
	var compID pgtype.UUID
	if err = compID.Scan(c.Params("company_id")); err != nil {
		return routeutils.DefaultCustomStatusResponse(c, fiber.StatusBadRequest, "Invalid company_id")
	}
	data, err := sqlops.Queries.GetLeadCountPerUser(ctx, compID)
	if err != nil {
		return routeutils.DefaultCustomStatusResponse(c, fiber.StatusInternalServerError, "Failed to fetch user lead counts")
	}
	return routeutils.SuccessResponse(c, "User lead counts fetched", data)
}

// GetEventStatusSummary — count of events grouped by status
func GetEventStatusSummary(c *fiber.Ctx) error {
	ctx, err := routeutils.SetupRoute(c, nil)
	if err != nil {
		return err
	}
	var compID pgtype.UUID
	if err = compID.Scan(c.Params("company_id")); err != nil {
		return routeutils.DefaultCustomStatusResponse(c, fiber.StatusBadRequest, "Invalid company_id")
	}
	data, err := sqlops.Queries.GetEventStatusSummary(ctx, compID)
	if err != nil {
		return routeutils.DefaultCustomStatusResponse(c, fiber.StatusInternalServerError, "Failed to fetch event status summary")
	}
	return routeutils.SuccessResponse(c, "Event status summary fetched", data)
}

// GetRecentLeads — latest N leads for an admin feed; accepts ?limit=20
func GetRecentLeads(c *fiber.Ctx) error {
	ctx, err := routeutils.SetupRoute(c, nil)
	if err != nil {
		return err
	}
	var compID pgtype.UUID
	if err = compID.Scan(c.Params("company_id")); err != nil {
		return routeutils.DefaultCustomStatusResponse(c, fiber.StatusBadRequest, "Invalid company_id")
	}
	limit := int32(20)
	if q := c.QueryInt("limit", 20); q > 0 && q <= 100 {
		limit = int32(q)
	}
	data, err := sqlops.Queries.GetRecentLeads(ctx, db.GetRecentLeadsParams{
		CompanyID: compID,
		Limit:     limit,
	})
	if err != nil {
		l.SLogger.Errorf("GetRecentLeads: %v", err)
		return routeutils.DefaultCustomStatusResponse(c, fiber.StatusInternalServerError, "Failed to fetch recent leads")
	}
	return routeutils.SuccessResponse(c, "Recent leads fetched", data)
}
