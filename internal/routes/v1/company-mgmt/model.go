package companymgmt

import "github.com/jackc/pgx/v5/pgtype"

type CreateCompanyRequest struct {
	CompanyName string `json:"company_name" validate:"required"`
	DisplayName string `json:"display_name" validate:"required"`
	CompanyLogo string `json:"company_logo"`
	GstNumber   string `json:"gst_number"`
	Address     string `json:"address"`
	ContactNo   string `json:"contact_no"`
	Website     string `json:"website"`
}

type UpdateCompanyRequest struct {
	CompanyName string `json:"company_name" validate:"required"`
	DisplayName string `json:"display_name" validate:"required"`
	CompanyLogo string `json:"company_logo"`
	GstNumber   string `json:"gst_number"`
	Address     string `json:"address"`
	ContactNo   string `json:"contact_no"`
	Website     string `json:"website"`
}

type CreateLocationRequest struct {
	CompanyID    pgtype.UUID `json:"company_id"    validate:"required"`
	LocationName string      `json:"location_name" validate:"required"`
	Address      string      `json:"address"`
	City         string      `json:"city"`
	State        string      `json:"state"`
	Country      string      `json:"country"`
	Pincode      string      `json:"pincode"`
	Latitude     float64     `json:"latitude"`
	Longitude    float64     `json:"longitude"`
}

type UpdateLocationRequest struct {
	LocationName string  `json:"location_name" validate:"required"`
	Address      string  `json:"address"`
	City         string  `json:"city"`
	State        string  `json:"state"`
	Country      string  `json:"country"`
	Pincode      string  `json:"pincode"`
	Latitude     float64 `json:"latitude"`
	Longitude    float64 `json:"longitude"`
}
