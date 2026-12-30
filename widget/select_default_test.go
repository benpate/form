package widget

import (
	"regexp"
	"testing"

	"github.com/benpate/form"
	"github.com/benpate/rosetta/mapof"
	"github.com/benpate/rosetta/null"
	"github.com/benpate/rosetta/schema"
	"github.com/stretchr/testify/require"
)

// colorCodes are the options for every select drawn in this file, in the order they render.
var colorCodes = []form.LookupCode{
	{Value: "slate", Label: "Slate", Group: "Cool"},
	{Value: "stone", Label: "Stone", Group: "Warm"},
	{Value: "olive", Label: "Olive", Group: "Earthy"},
}

// numberCodes are the options for the numeric and boolean selects, including the zero values.
var numberCodes = []form.LookupCode{
	{Value: "0", Label: "Zero"},
	{Value: "1", Label: "One"},
	{Value: "2.50", Label: "Two and a half"},
	{Value: "false", Label: "No"},
	{Value: "true", Label: "Yes"},
}

// defaultForm returns a Form that draws one widget of this type over the "field" path.
func defaultForm(widgetType string, element schema.Element, codes []form.LookupCode) form.Form {

	UseAll()

	return form.New(
		schema.New(schema.Object{
			Properties: schema.ElementMap{
				"field": element,
			},
		}),
		form.Element{
			Type:    widgetType,
			Path:    "field",
			Options: mapof.Template{"enum": codes},
		},
	)
}

// selectedOption returns the value of the <option> marked selected, or "" when none is.
func selectedOption(t *testing.T, html string) string {
	t.Helper()

	matches := regexp.MustCompile(`<option value="([^"]*)" selected="true">`).FindAllStringSubmatch(html, -1)
	require.LessOrEqual(t, len(matches), 1, "more than one option selected: %s", html)

	if len(matches) == 0 {
		return ""
	}

	return matches[0][1]
}

func TestSelect_MissingValueShowsTheSchemaDefault(t *testing.T) {

	test := func(name string, element schema.Element, codes []form.LookupCode, value mapof.Any, expected string) {
		t.Run(name, func(t *testing.T) {
			f := defaultForm("select", element, codes)

			result, err := f.Editor(value, nil)
			require.NoError(t, err)
			require.Equal(t, expected, selectedOption(t, result), "html: %s", result)
		})
	}

	required := schema.String{Default: "stone", Required: true}
	optional := schema.String{Default: "stone"}

	test("absent value, required", required, colorCodes, mapof.Any{}, "stone")
	test("absent value, optional", optional, colorCodes, mapof.Any{}, "stone")
	test("nil object", required, colorCodes, nil, "stone")
	test("stored blank is kept, optional", optional, colorCodes, mapof.Any{"field": ""}, "")
	test("stored blank is kept, required", required, colorCodes, mapof.Any{"field": ""}, "")
	test("stored value wins", required, colorCodes, mapof.Any{"field": "olive"}, "olive")
	test("no declared default", schema.String{Required: true}, colorCodes, mapof.Any{}, "")
	test("default with no matching option", schema.String{Default: "missing"}, colorCodes, mapof.Any{}, "")

	test("integer with no default", schema.Integer{}, numberCodes, mapof.Any{}, "")
	test("integer default", schema.Integer{Default: null.NewInt64(1)}, numberCodes, mapof.Any{}, "1")
	test("integer default of zero", schema.Integer{Default: null.NewInt64(0)}, numberCodes, mapof.Any{}, "0")
	test("number with no default", schema.Number{}, numberCodes, mapof.Any{}, "")
	test("number default", schema.Number{Default: null.NewFloat(2.5)}, numberCodes, mapof.Any{}, "2.50")
	test("number default matches a stored number", schema.Number{Default: null.NewFloat(1)}, numberCodes, mapof.Any{"field": 2.5}, "2.50")
	test("boolean with no default", schema.Boolean{}, numberCodes, mapof.Any{}, "")
	test("boolean default", schema.Boolean{Default: null.NewBool(true)}, numberCodes, mapof.Any{}, "true")

	test("array is never defaulted", schema.Array{Items: schema.String{Default: "stone"}}, colorCodes, mapof.Any{}, "")
}

func TestSelect_ViewShowsTheSchemaDefault(t *testing.T) {

	test := func(name string, value mapof.Any, expected string) {
		t.Run(name, func(t *testing.T) {
			f := defaultForm("select", schema.String{Default: "stone"}, colorCodes)

			result, err := f.Viewer(value, nil)
			require.NoError(t, err)
			require.Equal(t, `<div class="layout-value">`+expected+`</div>`, result)
		})
	}

	test("absent value", mapof.Any{}, "Stone")
	test("stored value wins", mapof.Any{"field": "olive"}, "Olive")
	test("stored blank is kept", mapof.Any{"field": ""}, "")
}

func TestSelectIcons_MissingValueChecksTheSchemaDefault(t *testing.T) {

	test := func(name string, element schema.Element, value mapof.Any, expected string) {
		t.Run(name, func(t *testing.T) {
			f := defaultForm("select-icons", element, colorCodes)

			result, err := f.Editor(value, nil)
			require.NoError(t, err)

			for _, code := range colorCodes {
				require.Equal(t, code.Value == expected, isChecked(result, code.Value), "%s: %s", code.Value, result)
			}
		})
	}

	test("absent value, optional", schema.String{Default: "stone"}, mapof.Any{}, "stone")
	test("absent value, required", schema.String{Default: "stone", Required: true}, mapof.Any{}, "stone")
	test("stored value wins", schema.String{Default: "stone"}, mapof.Any{"field": "olive"}, "olive")
	test("stored blank is kept", schema.String{Default: "stone"}, mapof.Any{"field": ""}, "")
	test("required with no default keeps the first", schema.String{Required: true}, mapof.Any{}, "slate")
}

func TestSelectGroup_MissingValueSelectsTheSchemaDefault(t *testing.T) {

	UseAll()

	f := form.New(
		schema.New(schema.Object{
			Properties: schema.ElementMap{
				"field": schema.String{Default: "Warm"},
				"child": schema.String{},
			},
		}),
		form.Element{
			Type:    "select-group",
			Path:    "field",
			Options: mapof.Template{"enum": colorCodes, "children": "child"},
		},
	)

	test := func(name string, value mapof.Any, expected string) {
		t.Run(name, func(t *testing.T) {
			result, err := f.Editor(value, nil)
			require.NoError(t, err)
			require.Equal(t, expected, selectedOption(t, result), "html: %s", result)
		})
	}

	test("absent value", mapof.Any{}, "Warm")
	test("stored value wins", mapof.Any{"field": "Earthy"}, "Earthy")
	test("stored blank is kept", mapof.Any{"field": ""}, "")
}
