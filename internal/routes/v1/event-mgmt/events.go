package eventmgmt

import (
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/youorg/event-backend/databases/sqlops"
	"github.com/youorg/event-backend/internal/gen/db"
	routeutils "github.com/youorg/event-backend/internal/routes/utils"
	l "github.com/youorg/event-backend/logger"
)

func GetAllEvents(c *fiber.Ctx) error {
	ctx, err := routeutils.SetupRoute(c, nil)
	if err != nil {
		return err
	}

	roleName, _ := ctx.Value(interface{}("roleName")).(string)
	companyID, _ := ctx.Value(interface{}("companyID")).(pgtype.UUID)

	// super.admin sees all events, others see only their company
	if roleName == "super.admin" {
		events, err := sqlops.Queries.GetAllEvents(ctx)
		if err != nil {
			return routeutils.DefaultCustomStatusResponse(c, fiber.StatusInternalServerError, "Failed to fetch events")
		}
		return routeutils.SuccessResponse(c, "Events fetched", events)
	}

	events, err := sqlops.Queries.GetEventsByCompanyID(ctx, companyID)
	if err != nil {
		return routeutils.DefaultCustomStatusResponse(c, fiber.StatusInternalServerError, "Failed to fetch events")
	}
	return routeutils.SuccessResponse(c, "Events fetched", events)
}

func GetEventByID(c *fiber.Ctx) error {
	ctx, err := routeutils.SetupRoute(c, nil)
	if err != nil {
		return err
	}
	var eventID pgtype.UUID
	if err = eventID.Scan(c.Params("event_id")); err != nil {
		return routeutils.DefaultCustomStatusResponse(c, fiber.StatusBadRequest, "Invalid event_id")
	}
	event, err := sqlops.Queries.GetEventByID(ctx, eventID)
	if err != nil {
		return routeutils.DefaultCustomStatusResponse(c, fiber.StatusNotFound, "Event not found")
	}
	return routeutils.SuccessResponse(c, "Event fetched", event)
}

func CreateEvent(c *fiber.Ctx) error {
	var req CreateEventRequest
	ctx, err := routeutils.SetupRoute(c, &req)
	if err != nil {
		return err
	}

	companyID, _ := ctx.Value(interface{}("companyID")).(pgtype.UUID)
	createdBy, _ := ctx.Value(interface{}("userID")).(pgtype.UUID)

	// Parse date
	eventDate, err := time.Parse("2006-01-02", req.EventDate)
	if err != nil {
		return routeutils.DefaultCustomStatusResponse(c, fiber.StatusBadRequest, "Invalid event_date format, use YYYY-MM-DD")
	}
	pgDate := pgtype.Date{Time: eventDate, Valid: true}

	params := db.CreateEventParams{
		CompanyID:   companyID,
		EventName:   req.EventName,
		EventDate:   pgDate,
		Status:      db.EventstatusUPCOMING,
		CreatedBy:   createdBy,
		Description: pgtype.Text{String: req.Description, Valid: req.Description != ""},
		Venue:       pgtype.Text{String: req.Venue, Valid: req.Venue != ""},
		City:        pgtype.Text{String: req.City, Valid: req.City != ""},
		State:       pgtype.Text{String: req.State, Valid: req.State != ""},
		Country:     pgtype.Text{String: req.Country, Valid: req.Country != ""},
		Latitude:    pgtype.Float8{Float64: req.Latitude, Valid: req.Latitude != 0},
		Longitude:   pgtype.Float8{Float64: req.Longitude, Valid: req.Longitude != 0},
		LocationID:  req.LocationID,
		BannerImage: pgtype.Text{String: req.BannerImage, Valid: req.BannerImage != ""},
	}

	if req.StartTime != "" {
		t, err := time.Parse("15:04", req.StartTime)
		if err == nil {
			params.StartTime = pgtype.Time{Microseconds: int64(t.Hour()*3600+t.Minute()*60) * 1e6, Valid: true}
		}
	}
	if req.EndTime != "" {
		t, err := time.Parse("15:04", req.EndTime)
		if err == nil {
			params.EndTime = pgtype.Time{Microseconds: int64(t.Hour()*3600+t.Minute()*60) * 1e6, Valid: true}
		}
	}

	eventID, err := sqlops.Queries.CreateEvent(ctx, params)
	if err != nil {
		l.SLogger.Errorf("CreateEvent: %v", err)
		return routeutils.DefaultCustomStatusResponse(c, fiber.StatusInternalServerError, "Failed to create event")
	}
	return routeutils.CreatedResponse(c, "Event created", fiber.Map{"event_id": eventID})
}

func UpdateEvent(c *fiber.Ctx) error {
	var req UpdateEventRequest
	ctx, err := routeutils.SetupRoute(c, &req)
	if err != nil {
		return err
	}
	var eventID pgtype.UUID
	if err = eventID.Scan(c.Params("event_id")); err != nil {
		return routeutils.DefaultCustomStatusResponse(c, fiber.StatusBadRequest, "Invalid event_id")
	}

	eventDate, err := time.Parse("2006-01-02", req.EventDate)
	if err != nil {
		return routeutils.DefaultCustomStatusResponse(c, fiber.StatusBadRequest, "Invalid event_date format")
	}

	status := db.EventstatusUPCOMING
	switch req.Status {
	case "ONGOING":
		status = db.EventstatusONGOING
	case "COMPLETED":
		status = db.EventstatusCOMPLETED
	case "CANCELLED":
		status = db.EventstatusCANCELLED
	}

	if err = sqlops.Queries.UpdateEvent(ctx, db.UpdateEventParams{
		EventName:   req.EventName,
		Description: pgtype.Text{String: req.Description, Valid: req.Description != ""},
		EventDate:   pgtype.Date{Time: eventDate, Valid: true},
		Venue:       pgtype.Text{String: req.Venue, Valid: req.Venue != ""},
		City:        pgtype.Text{String: req.City, Valid: req.City != ""},
		State:       pgtype.Text{String: req.State, Valid: req.State != ""},
		Country:     pgtype.Text{String: req.Country, Valid: req.Country != ""},
		Latitude:    pgtype.Float8{Float64: req.Latitude, Valid: req.Latitude != 0},
		Longitude:   pgtype.Float8{Float64: req.Longitude, Valid: req.Longitude != 0},
		Status:      status,
		BannerImage: pgtype.Text{String: req.BannerImage, Valid: req.BannerImage != ""},
		LocationID:  req.LocationID,
		EventID:     eventID,
	}); err != nil {
		return routeutils.DefaultCustomStatusResponse(c, fiber.StatusInternalServerError, "Failed to update event")
	}
	return routeutils.SuccessResponse(c, "Event updated", nil)
}

func UpdateEventStatus(c *fiber.Ctx) error {
	var req UpdateEventStatusRequest
	ctx, err := routeutils.SetupRoute(c, &req)
	if err != nil {
		return err
	}
	var eventID pgtype.UUID
	if err = eventID.Scan(c.Params("event_id")); err != nil {
		return routeutils.DefaultCustomStatusResponse(c, fiber.StatusBadRequest, "Invalid event_id")
	}

	status := db.EventstatusUPCOMING
	switch req.Status {
	case "ONGOING":
		status = db.EventstatusONGOING
	case "COMPLETED":
		status = db.EventstatusCOMPLETED
	case "CANCELLED":
		status = db.EventstatusCANCELLED
	}

	if err = sqlops.Queries.UpdateEventStatus(ctx, db.UpdateEventStatusParams{
		Status:  status,
		EventID: eventID,
	}); err != nil {
		return routeutils.DefaultCustomStatusResponse(c, fiber.StatusInternalServerError, "Failed to update event status")
	}
	return routeutils.SuccessResponse(c, "Event status updated", nil)
}

func DeleteEvent(c *fiber.Ctx) error {
	ctx, err := routeutils.SetupRoute(c, nil)
	if err != nil {
		return err
	}
	var eventID pgtype.UUID
	if err = eventID.Scan(c.Params("event_id")); err != nil {
		return routeutils.DefaultCustomStatusResponse(c, fiber.StatusBadRequest, "Invalid event_id")
	}
	if err = sqlops.Queries.DeleteEvent(ctx, eventID); err != nil {
		return routeutils.DefaultCustomStatusResponse(c, fiber.StatusInternalServerError, "Failed to delete event")
	}
	return routeutils.SuccessResponse(c, "Event deleted", nil)
}

func GetAssignedUsers(c *fiber.Ctx) error {
	ctx, err := routeutils.SetupRoute(c, nil)
	if err != nil {
		return err
	}
	var eventID pgtype.UUID
	if err = eventID.Scan(c.Params("event_id")); err != nil {
		return routeutils.DefaultCustomStatusResponse(c, fiber.StatusBadRequest, "Invalid event_id")
	}
	users, err := sqlops.Queries.GetAssignedUsersByEventID(ctx, eventID)
	if err != nil {
		return routeutils.DefaultCustomStatusResponse(c, fiber.StatusInternalServerError, "Failed to fetch assigned users")
	}
	return routeutils.SuccessResponse(c, "Assigned users fetched", users)
}

func AssignUser(c *fiber.Ctx) error {
	var req AssignUserRequest
	ctx, err := routeutils.SetupRoute(c, &req)
	if err != nil {
		return err
	}
	var eventID pgtype.UUID
	if err = eventID.Scan(c.Params("event_id")); err != nil {
		return routeutils.DefaultCustomStatusResponse(c, fiber.StatusBadRequest, "Invalid event_id")
	}
	assignedBy, _ := ctx.Value(interface{}("userID")).(pgtype.UUID)
	id, err := sqlops.Queries.AssignUserToEvent(ctx, db.AssignUserToEventParams{
		EventID:    eventID,
		UserID:     req.UserID,
		AssignedBy: assignedBy,
	})
	if err != nil {
		l.SLogger.Errorf("AssignUserToEvent: %v", err)
		return routeutils.DefaultCustomStatusResponse(c, fiber.StatusInternalServerError, "Failed to assign user")
	}
	return routeutils.CreatedResponse(c, "User assigned to event", fiber.Map{"assignment_id": id})
}

func RemoveUser(c *fiber.Ctx) error {
	ctx, err := routeutils.SetupRoute(c, nil)
	if err != nil {
		return err
	}
	var eventID, userID pgtype.UUID
	if err = eventID.Scan(c.Params("event_id")); err != nil {
		return routeutils.DefaultCustomStatusResponse(c, fiber.StatusBadRequest, "Invalid event_id")
	}
	if err = userID.Scan(c.Params("user_id")); err != nil {
		return routeutils.DefaultCustomStatusResponse(c, fiber.StatusBadRequest, "Invalid user_id")
	}
	if err = sqlops.Queries.RemoveUserFromEvent(ctx, db.RemoveUserFromEventParams{
		EventID: eventID,
		UserID:  userID,
	}); err != nil {
		return routeutils.DefaultCustomStatusResponse(c, fiber.StatusInternalServerError, "Failed to remove user")
	}
	return routeutils.SuccessResponse(c, "User removed from event", nil)
}

func GetMyEvents(c *fiber.Ctx) error {
	ctx, err := routeutils.SetupRoute(c, nil)
	if err != nil {
		return err
	}
	userID, _ := ctx.Value(interface{}("userID")).(pgtype.UUID)
	events, err := sqlops.Queries.GetEventsByUserAssignment(ctx, userID)
	if err != nil {
		return routeutils.DefaultCustomStatusResponse(c, fiber.StatusInternalServerError, "Failed to fetch events")
	}
	return routeutils.SuccessResponse(c, "My events fetched", events)
}
