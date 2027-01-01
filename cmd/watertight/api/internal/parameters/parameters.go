// Package parameters reads the query string of every route that takes one.
package parameters

import (
	"encoding"
	"fmt"
	"reflect"
	"slices"
	"strconv"

	"github.com/gofiber/fiber/v2"
)

// Invalid is the only error Parse returns.
type Invalid struct{ Name string }

func (e *Invalid) Error() string { return "invalid parameter " + e.Name }

// Parse fills expected, a pointer to a struct with `query` tags, and always reads the page. What wasn't given stays as
// it was. A name nobody expects is refused, as a misspelt filter would return everything.
func Parse(c *fiber.Ctx, expected any) (*Page, error) {
	given := map[string][]string{}
	c.Context().QueryArgs().VisitAll(func(name, value []byte) {
		given[string(name)] = append(given[string(name)], string(value))
	})

	page := &Page{Limit: defaultLimit}
	fields := fieldsOf(page)
	for name, field := range fieldsOf(expected) {
		if _, taken := fields[name]; taken {
			panic("parameters: " + name + " belongs to the page")
		}
		fields[name] = field
	}

	var invalid []string
	for name, values := range given {
		field, known := fields[name]
		if !known || len(values) > 1 || values[0] == "" || set(field, values[0]) != nil {
			invalid = append(invalid, name)
		}
	}
	if len(invalid) > 0 {
		return nil, &Invalid{Name: slices.Min(invalid)}
	}
	page.Limit = min(page.Limit, maxLimit)
	return page, nil
}

func fieldsOf(expected any) map[string]reflect.Value {
	s := reflect.ValueOf(expected).Elem()
	fields := make(map[string]reflect.Value, s.NumField())
	for i := range s.NumField() {
		name := s.Type().Field(i).Tag.Get("query")
		if name == "" {
			panic(fmt.Sprintf("parameters: %s.%s has no query tag", s.Type(), s.Type().Field(i).Name))
		}
		fields[name] = s.Field(i)
	}
	return fields
}

func set(field reflect.Value, text string) error {
	if field.Kind() == reflect.Pointer {
		field.Set(reflect.New(field.Type().Elem()))
		field = field.Elem()
	}
	var err error
	switch into := field.Addr().Interface().(type) {
	case encoding.TextUnmarshaler:
		err = into.UnmarshalText([]byte(text))
	case *string:
		*into = text
	case *int:
		*into, err = strconv.Atoi(text)
	case *bool:
		*into, err = strconv.ParseBool(text)
	default:
		panic(fmt.Sprintf("parameters: can't read a %s", field.Type()))
	}
	return err
}
