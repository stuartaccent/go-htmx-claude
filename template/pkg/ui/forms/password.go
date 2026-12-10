package forms

// CheckPassword records an error on field unless password is 12 to 72 bytes:
// long enough to resist guessing, and within what bcrypt hashes.
func CheckPassword(form *Base, field, password string) {
	switch {
	case len(password) < 12:
		form.AddError(field, "Must be at least 12 characters")
	case len(password) > 72:
		form.AddError(field, "Must be at most 72 characters")
	}
}
