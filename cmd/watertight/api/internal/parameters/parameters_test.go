package parameters

import (
	"errors"
	"testing"
	"time"
	"uuid"

	"github.com/gofiber/fiber/v2"
	"github.com/valyala/fasthttp"
)

type everyKind struct {
	Text string     `query:"text"`
	N    int        `query:"n"`
	Flag *bool      `query:"flag"`
	ID   *uuid.UUID `query:"id"`
	From *time.Time `query:"from"`
}

func parse(t *testing.T, query string, expected any) (*Page, error) {
	t.Helper()
	app := fiber.New()
	r := &fasthttp.RequestCtx{}
	r.Request.SetRequestURI("/?" + query)
	c := app.AcquireCtx(r)
	defer app.ReleaseCtx(c)
	return Parse(c, expected)
}

func TestParse(t *testing.T) {
	var got everyKind
	page, err := parse(t, "text=a%20b&n=-3&flag=false&id=01a2ce9d-5ab4-7299-8bd5-3bec070a8d7e&from=2026-01-05T09:00:00Z&limit=7", &got)
	if err != nil {
		t.Fatal(err)
	}
	if got.Text != "a b" || got.N != -3 || got.Flag == nil || *got.Flag || got.ID == nil || got.From == nil || got.From.Day() != 5 || page.Limit != 7 {
		t.Errorf("%+v %+v", got, page)
	}
}

func TestParseNothingGiven(t *testing.T) {
	var got everyKind
	page, err := parse(t, "", &got)
	if err != nil || got != (everyKind{}) || page.Limit != defaultLimit || page.Cursor != nil {
		t.Errorf("%+v %+v %v", got, page, err)
	}
}

func TestParseRefuses(t *testing.T) {
	for query, name := range map[string]string{
		"txet=a": "txet", "Text=a": "Text", "text=": "text", "text=a&text=b": "text", "n=x": "n", "flag=maybe": "flag",
		"id=1": "id", "from=yesterday": "from", "limit=0": "limit", "limit=-1": "limit", "limit=x": "limit",
		"limit=99999999999999999999": "limit", "cursor=zzz": "cursor", "cursor=e30": "cursor", "z=1&b=2": "b",
	} {
		_, err := parse(t, query, &everyKind{})
		if invalid, ok := errors.AsType[*Invalid](err); !ok || invalid.Name != name {
			t.Errorf("%s: %v", query, err)
		}
	}
}

func TestParsePanicsOnAMistakenStruct(t *testing.T) {
	for name, expected := range map[string]any{
		"no tag": &struct{ A string }{},
		"the page": &struct {
			A int `query:"limit"`
		}{},
		"a kind it can't read": &struct {
			A float64 `query:"a"`
		}{},
	} {
		func() {
			defer func() {
				if recover() == nil {
					t.Error(name)
				}
			}()
			parse(t, "a=1", expected)
		}()
	}
}
