package forms

import (
	"context"
	"html"
	"io"

	"echo.go.dev/pkg/validate"
	"github.com/a-h/templ"
)

type Base struct {
	Errors validate.Messages `json:"-"`
}

func (f *Base) SetErrors(errs validate.Messages) {
	f.Errors = errs
}

// AddError records a single field error alongside whatever SetErrors may
// already have populated (e.g. from validator tag failures), for
// business-rule checks that can't be expressed as a validate tag -- such
// as ParseDate's format check below.
func (f *Base) AddError(key, msg string) {
	if f.Errors == nil {
		f.Errors = validate.Messages{}
	}
	f.Errors[key] = msg
}

func (f *Base) HasErrors() bool {
	return len(f.Errors) > 0
}

func (f *Base) Error(key string) templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		if f.Errors != nil {
			if msg, ok := f.Errors[key]; ok {
				_, err := io.WriteString(w, `<p class="text-error">`+html.EscapeString(msg)+`</p>`)
				return err
			}
		}
		return nil
	})
}
