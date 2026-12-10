package fragment

import (
	"context"
	"io"
	"testing"

	"echo.go.dev/pkg/auth"
	"echo.go.dev/pkg/middleware"
	"github.com/labstack/echo/v5"
)

type testView struct{}

func (testView) Load(context.Context, *middleware.CustomContext) error { return nil }
func (testView) Render(context.Context, io.Writer) error               { return nil }

type testEdit struct{ testView }

func (testEdit) Submit(*echo.Context, *middleware.CustomContext) (SubmitResult, error) {
	return SubmitOK, nil
}

// Every edit needs a permission: a fragment registered without one needs
// System Admin to submit.
func TestRegisterDefaultsSubmitToSystemAdmin(t *testing.T) {
	tests := []struct {
		name        string
		reg         Registration
		wantSubmit  auth.Permission
		wantMutable bool
	}{
		{"TestNoPerms", Registration{Factory: func() Component { return testEdit{} }}, auth.PermSystemAdmin, true},
		{"TestLoadPerm", Registration{Factory: func() Component { return testEdit{} }, LoadPermission: 1 << 1}, 1 << 1, true},
		{"TestSubmitPerm", Registration{Factory: func() Component { return testEdit{} }, SubmitPermission: 1 << 2}, 1 << 2, true},
		{"TestView", Registration{Factory: func() Component { return testView{} }}, auth.PermSystemAdmin, false},
	}
	for _, tt := range tests {
		Register(tt.name, tt.reg)
		reg, _ := Lookup(tt.name)
		if reg.SubmitPerm() != tt.wantSubmit || reg.Mutable() != tt.wantMutable {
			t.Errorf("%s: SubmitPerm %d, Mutable %v; want %d, %v", tt.name, reg.SubmitPerm(), reg.Mutable(), tt.wantSubmit, tt.wantMutable)
		}
	}
}

// A render nothing decided for is read-only.
func TestEditableDefaultsToFalse(t *testing.T) {
	ctx := context.Background()
	if Editable(ctx) {
		t.Error("Editable with nothing set = true")
	}
	if !Editable(WithEditable(ctx, true)) || Editable(WithEditable(ctx, false)) {
		t.Error("Editable doesn't return what WithEditable set")
	}
}
