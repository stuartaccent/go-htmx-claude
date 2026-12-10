package validate

import (
	"errors"
	"testing"

	"github.com/go-playground/validator/v10"
)

func TestFormatError(t *testing.T) {
	type form struct {
		Email          string `validate:"omitempty,email"`
		Link           string `validate:"omitempty,url"`
		NA             bool
		Capacity       int32 `validate:"required_without=NA"`
		Source         string
		Material       int64 `validate:"excluded_if=Source polymer"`
		CodeRangeStart int32
		CodeRangeEnd   int32  `validate:"gtcsfield=CodeRangeStart"`
		Odd            string `validate:"omitempty,alpha"`
	}
	f := form{
		Email:          "nope",
		Link:           "nope",
		Source:         "polymer",
		Material:       1,
		CodeRangeStart: 10,
		CodeRangeEnd:   5,
		Odd:            "123",
	}
	var errs validator.ValidationErrors
	if !errors.As(New().Validate(f), &errs) {
		t.Fatal("expected validation errors")
	}
	got := AsMessages(errs)
	want := Messages{
		"Email":        "Invalid email address",
		"Link":         "Invalid URL",
		"Capacity":     "Is required",
		"Material":     "Must be left empty",
		"CodeRangeEnd": "Must be greater than code range start",
		"Odd":          "Is invalid",
	}
	for field, msg := range want {
		if got[field] != msg {
			t.Errorf("%s: got %q; want %q", field, got[field], msg)
		}
	}
	if len(got) != len(want) {
		t.Errorf("got %d messages %v; want %d", len(got), got, len(want))
	}
}
