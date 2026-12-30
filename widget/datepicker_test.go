package widget

import (
	"testing"

	"github.com/benpate/form"
	"github.com/benpate/rosetta/mapof"
	"github.com/benpate/rosetta/schema"
	"github.com/stretchr/testify/require"
)

// getDateTestSchema returns a schema with required, optional, and conditional date fields
func getDateTestSchema() schema.Schema {
	return schema.New(schema.Object{
		Properties: schema.ElementMap{
			"start":    schema.String{Required: true},
			"end":      schema.String{},
			"until":    schema.String{RequiredIf: "open is false"},
			"open":     schema.Boolean{},
			"birthday": schema.Integer{},
		},
	})
}

// renderDateWidget draws one date or datetime element against getDateTestSchema
func renderDateWidget(t *testing.T, element form.Element) string {
	t.Helper()
	UseAll()

	f := form.New(getDateTestSchema(), element)
	result, err := f.Editor(nil, testLookupProvider{})
	require.NoError(t, err)
	return result
}

func TestDatePicker_Required(t *testing.T) {

	// required renders the element and confirms whether the "required" attribute is present
	required := func(element form.Element, expected bool) {
		t.Helper()
		result := renderDateWidget(t, element)

		if expected {
			require.Contains(t, result, `required="true"`, "%s %s", element.Type, element.Path)
		} else {
			require.NotContains(t, result, `required`, "%s %s", element.Type, element.Path)
		}
	}

	for _, widgetType := range []string{"date", "datetime"} {
		required(form.Element{Type: widgetType, Path: "start"}, true)
		required(form.Element{Type: widgetType, Path: "end"}, false)
		required(form.Element{Type: widgetType, Path: "end", Options: mapof.Template{"required": true}}, true)
		required(form.Element{Type: widgetType, Path: "end", Options: mapof.Template{"required": false}}, false)
		required(form.Element{Type: widgetType, Path: "birthday"}, false)
		required(form.Element{Type: widgetType, Path: "missing"}, false)
		required(form.Element{Type: widgetType, Path: "missing", Options: mapof.Template{"required": true}}, true)
	}
}

func TestDatePicker_RequiredIf(t *testing.T) {

	// requiredIf renders the element and confirms the requiredIf behavior it installs, if any
	requiredIf := func(element form.Element, condition string) {
		t.Helper()
		result := renderDateWidget(t, element)

		if condition == "" {
			require.NotContains(t, result, "requiredIf", "%s %s", element.Type, element.Path)
			return
		}

		require.Contains(t, result, "install requiredIf(condition:&#39;"+condition+"&#39;)", "%s %s", element.Type, element.Path)
	}

	for _, widgetType := range []string{"date", "datetime"} {
		requiredIf(form.Element{Type: widgetType, Path: "until"}, "open is false")
		requiredIf(form.Element{Type: widgetType, Path: "end"}, "")
		requiredIf(form.Element{Type: widgetType, Path: "end", Options: mapof.Template{"required-if": "open is true"}}, "open is true")
		requiredIf(form.Element{Type: widgetType, Path: "until", Options: mapof.Template{"required-if": "open is true"}}, "open is false")
	}
}

func TestDatePicker_Scripts(t *testing.T) {

	t.Run("required with today's date as its default", func(t *testing.T) {
		result := renderDateWidget(t, form.Element{Type: "date", Path: "start", Options: mapof.Template{"default": "now"}})
		require.Equal(t, `<input type="date" name="start" id="datepicker-start" value="" tabIndex="0" required="true" data-script="on load if my value is &#34;&#34; then make a Date set my valueAsDate to it">`, result)
	})

	t.Run("conditional and defaulted, in one script", func(t *testing.T) {
		result := renderDateWidget(t, form.Element{Type: "datetime", Path: "until", Options: mapof.Template{"default": "now"}})
		require.Equal(t, `<input type="datetime-local" name="until" id="datetimepicker-until" value="" tabIndex="0" data-script="install requiredIf(condition:&#39;open is false&#39;) on load if my value is &#34;&#34; then make a Date set my valueAsDate to it">`, result)
	})

	t.Run("a default other than now adds no script", func(t *testing.T) {
		result := renderDateWidget(t, form.Element{Type: "date", Path: "end", Options: mapof.Template{"default": "tomorrow"}})
		require.Equal(t, `<input type="date" name="end" id="datepicker-end" value="" tabIndex="0">`, result)
	})
}

func TestRequiredIfCondition(t *testing.T) {

	element := form.Element{Options: mapof.Template{"required-if": "open is true"}}

	require.Equal(t, "open is false", requiredIfCondition(&element, schema.String{RequiredIf: "open is false"}, nil))
	require.Equal(t, "open is true", requiredIfCondition(&element, schema.String{}, nil))
	require.Equal(t, "open is true", requiredIfCondition(&element, schema.Integer{}, nil))
	require.Equal(t, "open is true", requiredIfCondition(&element, nil, nil))
	require.Equal(t, "open is false", requiredIfCondition(nil, schema.String{RequiredIf: "open is false"}, nil))
	require.Equal(t, "", requiredIfCondition(nil, nil, nil))
	require.Equal(t, "", requiredIfCondition(&form.Element{}, schema.String{}, nil))
}
