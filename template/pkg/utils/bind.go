package utils

import (
	"errors"
	"fmt"
	"reflect"
	"strings"

	"echo.go.dev/pkg/validate"
	"github.com/go-playground/validator/v10"
	"github.com/labstack/echo/v5"
)

// ErrDecode indicates the request body/params could not be decoded into the
// target type at all, as distinct from a decoded value failing validation.
var ErrDecode = errors.New("bind: could not decode request")

func Bind(c *echo.Context, v any) error {
	if err := c.Bind(v); err != nil {
		return fmt.Errorf("%w: %w", ErrDecode, err)
	}
	trimStrings(reflect.ValueOf(v))
	if err := c.Validate(v); err != nil {
		if form, ok := v.(Form); ok {
			if errs, ok := errors.AsType[validator.ValidationErrors](err); ok {
				form.SetErrors(validate.AsMessages(errs))
			}
		}
		return fmt.Errorf("validate request: %w", err)
	}
	return nil
}

type Form interface {
	SetErrors(validator validate.Messages)
}

// trimStrings trims the surrounding spaces off every string field (and
// string slice element) it can set, through nested and embedded structs, so
// a typed "  Left " or a name of spaces never reaches validation or the
// database as is.
func trimStrings(v reflect.Value) {
	switch v.Kind() {
	case reflect.Pointer:
		if !v.IsNil() {
			trimStrings(v.Elem())
		}
	case reflect.Struct:
		// Descend into every field: an embedded struct can be unexported
		// yet hold exported, settable fields. Only the leaves check CanSet.
		for _, field := range v.Fields() {
			trimStrings(field)
		}
	case reflect.Slice:
		if v.CanSet() && v.Type().Elem().Kind() == reflect.String {
			for i := range v.Len() {
				v.Index(i).SetString(strings.TrimSpace(v.Index(i).String()))
			}
		}
	case reflect.String:
		if v.CanSet() {
			v.SetString(strings.TrimSpace(v.String()))
		}
	}
}
