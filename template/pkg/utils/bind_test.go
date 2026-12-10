package utils

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"echo.go.dev/pkg/validate"
	"github.com/labstack/echo/v5"
)

type bindTestForm struct {
	Name   string `json:"name" validate:"required"`
	errors validate.Messages
}

func (f *bindTestForm) SetErrors(m validate.Messages) { f.errors = m }

func newBindTestContext(body string) *echo.Context {
	e := echo.New()
	e.Validator = validate.New()
	req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	return echo.NewContext(req, httptest.NewRecorder(), e)
}

func TestBindDecodeFailure(t *testing.T) {
	c := newBindTestContext(`{"name": `) // malformed JSON
	var form bindTestForm

	err := Bind(c, &form)
	if err == nil {
		t.Fatal("expected an error, got nil")
	}
	if !errors.Is(err, ErrDecode) {
		t.Fatalf("expected ErrDecode, got: %v", err)
	}
	if form.errors != nil {
		t.Fatalf("expected no form errors on a decode failure, got: %v", form.errors)
	}
}

func TestBindValidationFailure(t *testing.T) {
	c := newBindTestContext(`{}`) // valid JSON, missing required "name"
	var form bindTestForm

	err := Bind(c, &form)
	if err == nil {
		t.Fatal("expected an error, got nil")
	}
	if errors.Is(err, ErrDecode) {
		t.Fatalf("expected a validation error, not ErrDecode: %v", err)
	}
	if form.errors == nil {
		t.Fatal("expected form errors to be set on a validation failure")
	}
}

func TestBindSuccess(t *testing.T) {
	c := newBindTestContext(`{"name": "boilerplate"}`)
	var form bindTestForm

	if err := Bind(c, &form); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if form.Name != "boilerplate" {
		t.Fatalf("expected Name to be bound to %q, got %q", "boilerplate", form.Name)
	}
	if form.errors != nil {
		t.Fatalf("expected no form errors on success, got: %v", form.errors)
	}
}

func TestBindTrims(t *testing.T) {
	type inner struct {
		Code string `json:"code"`
	}
	var form struct {
		inner
		Name  string   `json:"name"`
		Tags  []string `json:"tags"`
		Count int      `json:"count"`
	}
	c := newBindTestContext(`{"name": "  Left \n", "code": " A1 ", "tags": [" x", "y "], "count": 2}`)
	if err := Bind(c, &form); err != nil {
		t.Fatalf("bind: %v", err)
	}
	if form.Name != "Left" || form.Code != "A1" || form.Tags[0] != "x" || form.Tags[1] != "y" || form.Count != 2 {
		t.Errorf("got %+v, want everything trimmed", form)
	}
}

func TestBindBlankFailsRequired(t *testing.T) {
	c := newBindTestContext(`{"name": "   "}`)
	var form bindTestForm
	if err := Bind(c, &form); err == nil {
		t.Fatal("a name of spaces passed required")
	}
	if form.errors["Name"] == "" {
		t.Errorf("no error on Name: %v", form.errors)
	}
}
