package forms

type UserEdit struct {
	Base
	IsActive bool `form:"is_active"`
	// NewPassword, when set, replaces the user's password.
	NewPassword string `form:"new_password"`
}

type UserPermissions struct {
	Base
	Permissions []int64 `form:"permissions"`
}

// UserCreate is a new user, added by an admin.
type UserCreate struct {
	Base
	Name     string `form:"name" validate:"required,max=200"`
	Email    string `form:"email" validate:"required,email,max=255"`
	Password string `form:"password"`
}

// PasswordChange is a signed-in user changing their own password.
type PasswordChange struct {
	Base
	Current string `form:"current"`
	New     string `form:"new"`
	Confirm string `form:"confirm"`
}

// SignIn is the sign-in form.
type SignIn struct {
	Base
	Email    string `form:"email"`
	Password string `form:"password"`
	Next     string `form:"next"`
}
