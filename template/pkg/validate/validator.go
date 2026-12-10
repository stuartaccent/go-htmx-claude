package validate

import (
	"reflect"
	"strings"
	"unicode"

	"github.com/go-playground/validator/v10"
	"github.com/shopspring/decimal"
)

// Validator wraps the go-playground/validator.
type Validator struct {
	validator *validator.Validate
}

// Messages represents a validation error.
type Messages map[string]string

// New creates a new instance of Validator.
func New() *Validator {
	v := validator.New()

	v.RegisterValidation("oneofslice", func(fl validator.FieldLevel) bool {
		param := fl.Param()

		parent := fl.Parent()
		slice := parent.FieldByName(param)
		if !slice.IsValid() {
			return false
		}

		val := fl.Field().Int()
		for i := 0; i < slice.Len(); i++ {
			if slice.Index(i).Int() == val {
				return true
			}
		}
		return false
	})

	v.RegisterCustomTypeFunc(func(field reflect.Value) any {
		if val, ok := field.Interface().(decimal.Decimal); ok {
			f, _ := val.Float64()
			return f
		}
		return nil
	}, decimal.Decimal{})

	return &Validator{validator: v}
}

// Validate returns a ValidationError if any.
func (cv *Validator) Validate(i any) error {
	return cv.validator.Struct(i)
}

func isNumericKind(k reflect.Kind) bool {
	switch k {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64,
		reflect.Float32, reflect.Float64:
		return true
	default:
		return false
	}
}

func isCollectionKind(k reflect.Kind) bool {
	switch k {
	case reflect.Slice, reflect.Array, reflect.Map:
		return true
	default:
		return false
	}
}

// fieldWords turns a Go field name into lower-case words for a message, e.g.
// CodeRangeStart -> "code range start".
func fieldWords(name string) string {
	var b strings.Builder
	for i, r := range name {
		if i > 0 && unicode.IsUpper(r) {
			b.WriteByte(' ')
		}
		b.WriteRune(unicode.ToLower(r))
	}
	return b.String()
}

// FormatError formats the error message for a given field error.
func FormatError(err validator.FieldError) string {
	if err != nil {
		isNumeric := isNumericKind(err.Kind())
		isCollection := isCollectionKind(err.Kind())

		switch err.Tag() {
		case "email":
			return "Invalid email address"

		case "url":
			return "Invalid URL"

		case "excluded_if":
			return "Must be left empty"

		case "gt":
			if isNumeric {
				return "Must be greater than " + err.Param()
			}
			if isCollection {
				return "Must contain more than " + err.Param() + " items"
			}
			return "Must be more than " + err.Param() + " characters long"

		case "gtcsfield":
			return "Must be greater than " + fieldWords(err.Param())

		case "gte":
			if isNumeric {
				return "Must be greater than or equal to " + err.Param()
			}
			if isCollection {
				return "Must contain at least " + err.Param() + " items"
			}
			return "Must be at least " + err.Param() + " characters long"

		case "len":
			if isNumeric {
				return "Must be exactly " + err.Param()
			}
			if isCollection {
				return "Must contain exactly " + err.Param() + " items"
			}
			return "Must be exactly " + err.Param() + " characters long"

		case "lt":
			if isNumeric {
				return "Must be less than " + err.Param()
			}
			if isCollection {
				return "Must contain fewer than " + err.Param() + " items"
			}
			return "Must be fewer than " + err.Param() + " characters long"

		case "lte":
			if isNumeric {
				return "Must be less than or equal to " + err.Param()
			}
			if isCollection {
				return "Must contain at most " + err.Param() + " items"
			}
			return "Must be at most " + err.Param() + " characters long"

		case "max":
			if isNumeric {
				return "Must be at most " + err.Param()
			}
			if isCollection {
				return "Must contain at most " + err.Param() + " items"
			}
			return "Must be at most " + err.Param() + " characters long"

		case "min":
			if isNumeric {
				return "Must be at least " + err.Param()
			}
			if isCollection {
				return "Must contain at least " + err.Param() + " items"
			}
			return "Must be at least " + err.Param() + " characters long"

		case "oneof":
			return "Must be one of " + strings.Join(strings.Split(err.Param(), " "), ", ")

		case "oneofslice":
			return "Must be one of the items in " + err.Param()

		case "required", "required_if", "required_with", "required_without":
			return "Is required"

		default:
			// Never the validator's own text: it names Go structs and fields.
			return "Is invalid"
		}
	}
	return ""
}

// AsMessages converts a validator.ValidationErrors to a Messages map.
func AsMessages(errs validator.ValidationErrors) Messages {
	msgs := make(Messages)
	for _, e := range errs {
		name := e.Field()
		msgs[name] = FormatError(e)
	}
	return msgs
}
