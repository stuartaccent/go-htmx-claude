package forms

// AppSettings is the app-wide settings row.
type AppSettings struct {
	Base
	SiteName     string `form:"site_name" validate:"required"`
	SupportEmail string `form:"support_email" validate:"omitempty,email"`
}
