# Event Backend — Complete API Reference

Base URL: `http://localhost:8080/api/v1`
Auth Header (all protected endpoints): `Authorization: Bearer <access_token>`

---

## AUTH

---

### POST /auth/admin/register
**Public — No token required**
Self-register as event.admin. Creates a new Company + admin user in one shot.

```json
{
  "first_name": "Rahul",
  "last_name": "Sharma",
  "user_name": "rahul.sharma",
  "email": "rahul@acmecorp.com",
  "phone_number": "9876543210",
  "password": "SecurePass@123",
  "company_name": "acmecorp",
  "display_name": "Acme Corporation"
}
```

**Response:**
```json
{
  "status": true,
  "message": "Admin registered successfully",
  "data": {
    "user_name": "rahul.sharma",
    "company_id": "uuid-here",
    "role": "event.admin"
  }
}
```

---

### POST /auth/login
**Public — No token required**

```json
{
  "user_name": "rahul.sharma",
  "password": "SecurePass@123"
}
```

**Response:**
```json
{
  "status": true,
  "message": "Login successful",
  "data": {
    "access_token": "eyJhbGciOiJIUzI1NiIs...",
    "refresh_token": "eyJhbGciOiJIUzI1NiIs...",
    "user_name": "rahul.sharma",
    "first_name": "Rahul",
    "last_name": "Sharma",
    "role_name": "event.admin",
    "company_id": "uuid-here",
    "company_name": "acmecorp",
    "is_password_set": true
  }
}
```

---

### POST /auth/change_password
**Roles: All**

```json
{
  "old_password": "SecurePass@123",
  "new_password": "NewSecurePass@456"
}
```

---

### POST /auth/refresh_token
**Public**

```json
{
  "refresh_token": "eyJhbGciOiJIUzI1NiIs..."
}
```

---

### POST /auth/logout
**Roles: All**
No body required. Client discards tokens.

---

## COMPANIES

---

### GET /companies
**Roles: super.admin, event.admin**
No body. Returns all companies.

---

### POST /companies
**Roles: super.admin, event.admin**

```json
{
  "company_name": "techexpo",
  "display_name": "Tech Expo Pvt Ltd",
  "company_logo": "https://example.com/logo.png",
  "gst_number": "29ABCDE1234F1Z5",
  "address": "123 MG Road, Bangalore",
  "contact_no": "9988776655",
  "website": "https://techexpo.in"
}
```

**Response:**
```json
{
  "status": true,
  "message": "Company created",
  "data": { "company_id": "uuid-here" }
}
```

---

### GET /companies/:company_id
**Roles: super.admin, event.admin**
No body.

---

### PUT /companies/:company_id
**Roles: super.admin, event.admin**

```json
{
  "company_name": "techexpo",
  "display_name": "Tech Expo India Pvt Ltd",
  "company_logo": "https://example.com/logo-v2.png",
  "gst_number": "29ABCDE1234F1Z5",
  "address": "456 Residency Road, Bangalore",
  "contact_no": "9988776655",
  "website": "https://techexpo.in"
}
```

---

### DELETE /companies/:company_id
**Roles: super.admin, event.admin**
No body. Soft deletes the company.

---

### PATCH /companies/:company_id/status
**Roles: super.admin, event.admin**

```json
{
  "is_active": false
}
```

---

## LOCATIONS

---

### GET /companies/:company_id/locations
**Roles: super.admin, event.admin**
No body.

---

### POST /companies/:company_id/locations
**Roles: super.admin, event.admin**

```json
{
  "location_name": "Bangalore Convention Centre",
  "address": "Tumkur Road, Bangalore",
  "city": "Bangalore",
  "state": "Karnataka",
  "country": "India",
  "pincode": "560073",
  "latitude": 12.9716,
  "longitude": 77.5946
}
```

**Response:**
```json
{
  "status": true,
  "message": "Location created",
  "data": { "location_id": "uuid-here" }
}
```

---

### GET /companies/:company_id/locations/:location_id
**Roles: super.admin, event.admin**
No body.

---

### PUT /companies/:company_id/locations/:location_id
**Roles: super.admin, event.admin**

```json
{
  "location_name": "Bangalore Convention Centre - Hall A",
  "address": "Tumkur Road, Bangalore",
  "city": "Bangalore",
  "state": "Karnataka",
  "country": "India",
  "pincode": "560073",
  "latitude": 12.9716,
  "longitude": 77.5946
}
```

---

### DELETE /companies/:company_id/locations/:location_id
**Roles: super.admin, event.admin**
No body.

---

## USERS

---

### GET /users
**Roles: super.admin only**
No body. Returns all users across all companies.

---

### GET /users/company/:company_id
**Roles: super.admin, event.admin**
No body. Returns users for a specific company.

---

### POST /users
**Roles: super.admin, event.admin**
Admin creates a new user (event.user or event.admin).

```json
{
  "first_name": "Amit",
  "last_name": "Kumar",
  "user_name": "amit.kumar",
  "email": "amit@acmecorp.com",
  "phone_number": "9123456789",
  "password": "TempPass@123",
  "company_id": "uuid-of-company",
  "location_id": "uuid-of-location",
  "role_name": "event.user",
  "language_preference": "EN"
}
```

Note: `role_name` accepts `"event.user"` or `"event.admin"`. `language_preference` accepts `"EN"` or `"HI"`.

**Response:**
```json
{
  "status": true,
  "message": "User created successfully",
  "data": {
    "user_id": "uuid-here",
    "user_name": "amit.kumar"
  }
}
```

---

### GET /users/:user_id
**Roles: super.admin, event.admin**
No body.

---

### PUT /users/:user_id
**Roles: super.admin, event.admin**

```json
{
  "first_name": "Amit",
  "last_name": "Kumar Singh",
  "user_name": "amit.kumar",
  "email": "amit.new@acmecorp.com",
  "phone_number": "9123456789",
  "location_id": "uuid-of-location",
  "role_name": "event.user",
  "language_preference": "HI"
}
```

---

### DELETE /users/:user_id
**Roles: super.admin, event.admin**
No body. Soft deletes the user.

---

### PATCH /users/:user_id/role
**Roles: super.admin, event.admin**
Change a user's role.

```json
{
  "role_name": "event.admin"
}
```

Note: `role_name` accepts `"event.user"` or `"event.admin"`.

---

### PATCH /users/:user_id/status
**Roles: super.admin, event.admin**

```json
{
  "is_active": false
}
```

---

### POST /users/:user_id/reset_password
**Roles: super.admin, event.admin**
Admin resets a user's password (forces is_password_set = false).

```json
{
  "new_password": "ResetPass@789"
}
```

---

## EVENTS

---

### GET /events
**Roles: All**
No body.
- `super.admin` → sees all events across all companies
- `event.admin` → sees only their company's events
- `event.user` → sees only their company's events

---

### POST /events
**Roles: super.admin, event.admin**

```json
{
  "event_name": "India Tech Summit 2025",
  "description": "Annual technology summit for enterprise leaders",
  "event_date": "2025-08-15",
  "start_time": "09:00",
  "end_time": "18:00",
  "venue": "Bangalore International Exhibition Centre",
  "city": "Bangalore",
  "state": "Karnataka",
  "country": "India",
  "latitude": 13.1986,
  "longitude": 77.7066,
  "location_id": "uuid-of-location",
  "banner_image": "https://supabase-url/storage/v1/object/public/event-files/banners/..."
}
```

Note: `event_date` must be `YYYY-MM-DD`. `start_time` / `end_time` must be `HH:MM` (24h).

**Response:**
```json
{
  "status": true,
  "message": "Event created",
  "data": { "event_id": "uuid-here" }
}
```

---

### GET /events/:event_id
**Roles: All**
No body.

---

### PUT /events/:event_id
**Roles: super.admin, event.admin**

```json
{
  "event_name": "India Tech Summit 2025 — Updated",
  "description": "Updated description",
  "event_date": "2025-08-16",
  "start_time": "10:00",
  "end_time": "19:00",
  "venue": "Bangalore International Exhibition Centre",
  "city": "Bangalore",
  "state": "Karnataka",
  "country": "India",
  "latitude": 13.1986,
  "longitude": 77.7066,
  "location_id": "uuid-of-location",
  "banner_image": "https://...",
  "status": "UPCOMING"
}
```

---

### DELETE /events/:event_id
**Roles: super.admin, event.admin**
No body. Soft deletes the event.

---

### PATCH /events/:event_id/status
**Roles: super.admin, event.admin**

```json
{
  "status": "ONGOING"
}
```

Note: `status` accepts `"UPCOMING"`, `"ONGOING"`, `"COMPLETED"`, `"CANCELLED"`.

---

### GET /events/:event_id/users
**Roles: super.admin, event.admin**
No body. Returns users assigned to the event.

---

### POST /events/:event_id/users
**Roles: super.admin, event.admin**
Assign a user to work at an event.

```json
{
  "user_id": "uuid-of-user"
}
```

---

### DELETE /events/:event_id/users/:user_id
**Roles: super.admin, event.admin**
No body. Removes user assignment from event.

---

### GET /events/my/events
**Roles: All**
No body. Returns events assigned to the currently logged-in user.

---

## LEADS

---

### POST /leads
**Roles: All**
Capture a lead. Use `source` to indicate how it was captured.

**Manual entry:**
```json
{
  "event_id": "uuid-of-event",
  "location_id": "uuid-of-location",
  "visitor_name": "Priya Mehta",
  "visitor_email": "priya@visitorcorp.com",
  "visitor_phone": "9001234567",
  "visitor_company": "Visitor Corp",
  "visitor_designation": "CTO",
  "source": "MANUAL",
  "notes": "Very interested in enterprise plan",
  "capture_latitude": 12.9716,
  "capture_longitude": 77.5946
}
```

**QR scan:**
```json
{
  "event_id": "uuid-of-event",
  "location_id": "uuid-of-location",
  "source": "QR_SCAN",
  "raw_data": "MECARD:N:Priya Mehta;EMAIL:priya@visitorcorp.com;TEL:9001234567;;",
  "qr_image_url": "https://supabase-url/storage/.../qr_images/uuid.jpg",
  "visitor_name": "Priya Mehta",
  "visitor_email": "priya@visitorcorp.com",
  "visitor_phone": "9001234567",
  "capture_latitude": 12.9716,
  "capture_longitude": 77.5946
}
```

**Voice note:**
```json
{
  "event_id": "uuid-of-event",
  "source": "VOICE_NOTE",
  "voice_note_url": "https://supabase-url/storage/.../voice_notes/uuid.mp3",
  "raw_data": "Transcription: Visitor name is Priya Mehta, interested in product demo",
  "visitor_name": "Priya Mehta",
  "capture_latitude": 12.9716,
  "capture_longitude": 77.5946
}
```

**Visiting card scan:**
```json
{
  "event_id": "uuid-of-event",
  "source": "VISITING_CARD",
  "visiting_card_url": "https://supabase-url/storage/.../visiting_cards/uuid.jpg",
  "visitor_name": "Priya Mehta",
  "visitor_email": "priya@visitorcorp.com",
  "visitor_phone": "9001234567",
  "visitor_company": "Visitor Corp",
  "visitor_designation": "CTO",
  "capture_latitude": 12.9716,
  "capture_longitude": 77.5946
}
```

Note: `source` accepts `"MANUAL"`, `"QR_SCAN"`, `"VOICE_NOTE"`, `"VISITING_CARD"`.

**Response:**
```json
{
  "status": true,
  "message": "Lead captured successfully",
  "data": { "lead_id": "uuid-here" }
}
```

---

### POST /leads/upload/voice_note
**Roles: All**
Upload voice note to Supabase. Returns URL for use in POST /leads.

```
Content-Type: multipart/form-data
Fields:
  file      → audio file (mp3, wav, m4a, etc.)
  event_id  → uuid-of-event  (form field, not JSON)
```

**Response:**
```json
{
  "status": true,
  "message": "File uploaded successfully",
  "data": {
    "public_url": "https://your-project.supabase.co/storage/v1/object/public/event-files/voice_notes/.../uuid.mp3",
    "store_path": "voice_notes/company-id/event-id/uuid.mp3"
  }
}
```

---

### POST /leads/upload/visiting_card
**Roles: All**
Upload visiting card image to Supabase.

```
Content-Type: multipart/form-data
Fields:
  file      → image file (jpg, png, etc.)
  event_id  → uuid-of-event
```

**Response:** Same structure as voice_note upload.

---

### POST /leads/upload/qr_image
**Roles: All**
Upload QR scan image to Supabase.

```
Content-Type: multipart/form-data
Fields:
  file      → image file (jpg, png, etc.)
  event_id  → uuid-of-event
```

**Response:** Same structure as voice_note upload.

---

### GET /leads/event/:event_id
**Roles: All**
No body. Returns all leads captured at a specific event.

---

### GET /leads/company/:company_id
**Roles: super.admin, event.admin**
No body. Returns all leads for a company.

---

### GET /leads/me
**Roles: All**
No body. Returns leads captured by the currently logged-in user.

---

### GET /leads/:lead_id
**Roles: All**
No body. Returns full lead detail.

---

### PUT /leads/:lead_id
**Roles: All**
Update visitor info on a lead.

```json
{
  "visitor_name": "Priya Mehta",
  "visitor_email": "priya.updated@visitorcorp.com",
  "visitor_phone": "9001234567",
  "visitor_company": "Visitor Corp Global",
  "visitor_designation": "VP Engineering",
  "notes": "Follow up scheduled for next week"
}
```

---

### DELETE /leads/:lead_id
**Roles: super.admin, event.admin**
No body. Soft deletes the lead.

---

## DASHBOARD

---

### GET /dashboard/summary
**Roles: super.admin only**
No body. Global totals — companies, users, events, leads.

**Response:**
```json
{
  "status": true,
  "message": "Global summary fetched",
  "data": {
    "total_companies": 12,
    "total_users": 145,
    "total_events": 38,
    "total_leads": 2104
  }
}
```

---

### GET /dashboard/company/:company_id/summary
**Roles: super.admin, event.admin**
No body. Company-level totals.

**Response:**
```json
{
  "status": true,
  "message": "Company summary fetched",
  "data": {
    "total_users": 18,
    "total_events": 5,
    "total_leads": 342
  }
}
```

---

### GET /dashboard/company/:company_id/events/leads
**Roles: super.admin, event.admin**
No body. Event-wise visitor (lead) count.

**Response:**
```json
{
  "status": true,
  "message": "Event-wise lead counts fetched",
  "data": [
    {
      "event_id": "uuid",
      "event_name": "India Tech Summit 2025",
      "event_date": "2025-08-15",
      "status": "COMPLETED",
      "city": "Bangalore",
      "state": "Karnataka",
      "lead_count": 184
    }
  ]
}
```

---

### GET /dashboard/company/:company_id/locations/leads
**Roles: super.admin, event.admin**
No body. Location-wise lead analysis.

**Response:**
```json
{
  "status": true,
  "message": "Location-wise lead counts fetched",
  "data": [
    {
      "location_id": "uuid",
      "location_name": "Bangalore Convention Centre",
      "city": "Bangalore",
      "state": "Karnataka",
      "country": "India",
      "lead_count": 220
    }
  ]
}
```

---

### GET /dashboard/company/:company_id/leads/source
**Roles: super.admin, event.admin**
No body. Lead capture method breakdown.

**Response:**
```json
{
  "status": true,
  "message": "Lead source breakdown fetched",
  "data": [
    { "source": "QR_SCAN",      "count": 120 },
    { "source": "VISITING_CARD","count": 85  },
    { "source": "MANUAL",       "count": 65  },
    { "source": "VOICE_NOTE",   "count": 40  }
  ]
}
```

---

### GET /dashboard/company/:company_id/leads/daily?from=YYYY-MM-DD&to=YYYY-MM-DD
**Roles: super.admin, event.admin**
No body. Time-wise daily lead counts.

Query params:
- `from` — start date (default: 30 days ago), format `YYYY-MM-DD`
- `to`   — end date (default: today), format `YYYY-MM-DD`

**Example:** `/dashboard/company/uuid/leads/daily?from=2025-08-01&to=2025-08-15`

**Response:**
```json
{
  "status": true,
  "message": "Daily lead counts fetched",
  "data": [
    { "day": "2025-08-01", "lead_count": 34 },
    { "day": "2025-08-02", "lead_count": 58 }
  ]
}
```

---

### GET /dashboard/event/:event_id/leads/hourly
**Roles: super.admin, event.admin**
No body. Hourly lead breakdown for a single event.

**Response:**
```json
{
  "status": true,
  "message": "Hourly lead counts fetched",
  "data": [
    { "hour": 9,  "lead_count": 12 },
    { "hour": 10, "lead_count": 28 },
    { "hour": 11, "lead_count": 45 }
  ]
}
```

---

### GET /dashboard/company/:company_id/events/top?limit=10
**Roles: super.admin, event.admin**
No body. Top events by lead count.

Query param: `limit` (default 10, max 100)

**Response:**
```json
{
  "status": true,
  "message": "Top events by leads fetched",
  "data": [
    {
      "event_id": "uuid",
      "event_name": "India Tech Summit 2025",
      "event_date": "2025-08-15",
      "city": "Bangalore",
      "state": "Karnataka",
      "status": "COMPLETED",
      "lead_count": 184
    }
  ]
}
```

---

### GET /dashboard/company/:company_id/users/leads
**Roles: super.admin, event.admin**
No body. Leads captured per user (user productivity report).

**Response:**
```json
{
  "status": true,
  "message": "User lead counts fetched",
  "data": [
    {
      "user_id": "uuid",
      "full_name": "Amit Kumar",
      "user_name": "amit.kumar",
      "lead_count": 87
    }
  ]
}
```

---

### GET /dashboard/company/:company_id/events/status
**Roles: super.admin, event.admin**
No body. Event count grouped by status.

**Response:**
```json
{
  "status": true,
  "message": "Event status summary fetched",
  "data": [
    { "status": "COMPLETED", "count": 3 },
    { "status": "UPCOMING",  "count": 2 },
    { "status": "ONGOING",   "count": 1 }
  ]
}
```

---

### GET /dashboard/company/:company_id/leads/recent?limit=20
**Roles: super.admin, event.admin**
No body. Recent lead feed for admin dashboard.

Query param: `limit` (default 20, max 100)

**Response:**
```json
{
  "status": true,
  "message": "Recent leads fetched",
  "data": [
    {
      "lead_id": "uuid",
      "visitor_name": "Priya Mehta",
      "visitor_email": "priya@visitorcorp.com",
      "visitor_phone": "9001234567",
      "source": "QR_SCAN",
      "created_at": "2025-08-15T11:34:22Z",
      "event_name": "India Tech Summit 2025",
      "captured_by_name": "Amit Kumar"
    }
  ]
}
```

---

## HEALTHCHECK

### GET /api/healthz
**Public**
No body.

**Response:**
```json
{
  "status": true,
  "message": "Event Backend is running"
}
```

---

## Error Response Format

All errors follow this shape:

```json
{
  "status": false,
  "message": "Human-readable error description"
}
```

Common HTTP status codes:
- `400` — Bad request / validation failed
- `401` — Missing or invalid token
- `403` — Insufficient role / forbidden
- `404` — Resource not found
- `409` — Conflict (duplicate username / company name)
- `500` — Internal server error

---

## Typical Field User Flow

```
1. POST /auth/login                            → get access_token
2. GET  /events/my/events                      → see assigned events
3. POST /leads/upload/visiting_card            → upload card image → get public_url
4. POST /leads  { source: "VISITING_CARD", visiting_card_url: public_url, ... }
5. GET  /leads/me                              → review captured leads
```

## Typical Admin Flow

```
1. POST /auth/admin/register                   → company + admin account created
2. POST /auth/login                            → get access_token
3. POST /companies/:id/locations               → add venues
4. POST /events                                → create event
5. POST /users                                 → create field users
6. POST /events/:id/users { user_id }          → assign users to event
7. GET  /dashboard/company/:id/summary         → view totals
8. GET  /dashboard/company/:id/events/leads    → event-wise visitor count
9. GET  /dashboard/company/:id/leads/daily     → time-wise analysis
10. GET /dashboard/company/:id/locations/leads → location-wise analysis
```
