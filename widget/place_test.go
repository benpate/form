package widget

import (
	"errors"
	"fmt"
	"net/url"
	"testing"

	"github.com/benpate/derp"
	"github.com/benpate/form"
	"github.com/benpate/rosetta/mapof"
	"github.com/benpate/rosetta/schema"
	"github.com/stretchr/testify/require"
)

// placeNumberForm returns a Place form whose coordinates are Numbers, as Emissary's are
func placeNumberForm() form.Form {
	UseAll()

	return form.New(
		schema.New(schema.Object{Properties: schema.ElementMap{
			"location": schema.Object{Properties: schema.ElementMap{
				"formatted": schema.String{MaxLength: 64},
				"latitude":  schema.Number{},
				"longitude": schema.Number{},
			}},
		}}),
		form.Element{Type: "place", Path: "location", Label: "Location"},
	)
}

func TestPlaceCoordinate(t *testing.T) {
	require.Equal(t, "0", placeCoordinate(""))
	require.Equal(t, "45.5231", placeCoordinate("45.5231"))
	require.Equal(t, " ", placeCoordinate(" "), "only an empty value is blank")
}

func TestPlace_SetURLValue_Blank(t *testing.T) {

	t.Run("blank coordinates clear the old ones", func(t *testing.T) {
		f := placeNumberForm()
		object := mapof.Any{"location": mapof.Any{"formatted": "Old", "latitude": 45.5, "longitude": -122.6}}

		err := f.SetURLValues(&object, url.Values{"location.formatted": {""}, "location.latitude": {""}, "location.longitude": {""}}, nil)

		require.NoError(t, err)
		location := object.GetMapOfAny("location")
		require.Equal(t, "", location.GetString("formatted"))
		require.Equal(t, 0.0, location.GetFloat("latitude"))
		require.Equal(t, 0.0, location.GetFloat("longitude"))
	})

	t.Run("coordinates that were not sent clear the old ones", func(t *testing.T) {
		f := placeNumberForm()
		object := mapof.Any{"location": mapof.Any{"latitude": 45.5, "longitude": -122.6}}

		require.NoError(t, f.SetURLValues(&object, url.Values{}, nil))
		require.Equal(t, 0.0, object.GetMapOfAny("location").GetFloat("latitude"))
	})
}

func TestPlace_SetURLValue_Refused(t *testing.T) {

	f := placeNumberForm()
	object := mapof.Any{}
	address := "1 Private Lane, Hometown"

	err := f.SetURLValues(&object, url.Values{"location.formatted": {address}, "location.latitude": {"north"}, "location.longitude": {"2"}}, nil)

	require.True(t, derp.IsValidation(err), "%v", err)
	require.Equal(t, "Location: location.latitude: Value must be a valid floating point number", derp.RootMessage(err))

	// Neither the posted coordinate nor the address appears anywhere in the chain
	for current := err; current != nil; current = errors.Unwrap(current) {
		require.NotContains(t, current.Error(), "north")

		derpError := derp.Error{}
		if errors.As(current, &derpError) {
			for _, detail := range derpError.Details {
				require.NotContains(t, fmt.Sprint(detail), "north")
				require.NotContains(t, fmt.Sprint(detail), address)
			}
		}
	}
}

// placeSearchBox renders a Place element over the given "location" schema, and returns the editor HTML
func placeSearchBox(t *testing.T, location schema.Element, options mapof.Any) string {

	t.Helper()
	UseAll()

	s := schema.New(schema.Object{
		Properties: schema.ElementMap{
			"label":    schema.String{},
			"location": location,
		},
	})

	element := form.Element{Type: "place", Path: "location", ID: "loc", Options: mapof.NewTemplate()}

	for key, value := range options {
		element.Options[key] = value
	}

	f := form.New(s, element)
	result, err := f.Editor(mapof.Any{}, nil)
	require.NoError(t, err)
	return result
}

// placeObject returns a "location" Object schema with the given required rules
func placeObject(required bool, requiredIf string) schema.Object {
	return schema.Object{
		Required:   required,
		RequiredIf: requiredIf,
		Properties: schema.ElementMap{
			"name":      schema.String{},
			"formatted": schema.String{},
			"latitude":  schema.Number{},
			"longitude": schema.Number{},
		},
	}
}

func TestPlace_Required_ObjectSchema(t *testing.T) {
	result := placeSearchBox(t, placeObject(true, ""), nil)
	require.Contains(t, result, `class="PlaceSelectSearch"`)
	require.Contains(t, result, `required="true"`)
}

func TestPlace_Required_ObjectSchemaOptional(t *testing.T) {
	result := placeSearchBox(t, placeObject(false, ""), nil)
	require.Contains(t, result, `class="PlaceSelectSearch"`)
	require.NotContains(t, result, `required`)
}

func TestPlace_Required_ObjectSchemaOption(t *testing.T) {
	result := placeSearchBox(t, placeObject(false, ""), mapof.Any{"required": true})
	require.Contains(t, result, `required="true"`)
}

func TestPlace_Required_ObjectSchemaOptionFalse(t *testing.T) {
	result := placeSearchBox(t, placeObject(false, ""), mapof.Any{"required": false})
	require.NotContains(t, result, `required`)
}

func TestPlace_Required_ObjectSchemaRequiredIf(t *testing.T) {
	result := placeSearchBox(t, placeObject(false, "label is not empty"), nil)
	require.Contains(t, result, `install requiredIf(condition:&#39;label is not empty&#39;)`)
	require.NotContains(t, result, `required="true"`)
}

func TestPlace_Required_ObjectSchemaRequiredIfOption(t *testing.T) {
	result := placeSearchBox(t, placeObject(false, ""), mapof.Any{"required-if": "label is not empty"})
	require.Contains(t, result, `install requiredIf(condition:&#39;label is not empty&#39;)`)
}

func TestPlace_Required_SchemaRequiredIfWinsOverOption(t *testing.T) {
	result := placeSearchBox(t, placeObject(false, "label is empty"), mapof.Any{"required-if": "label is not empty"})
	require.Contains(t, result, `install requiredIf(condition:&#39;label is empty&#39;)`)
	require.NotContains(t, result, `label is not empty`)
}

func TestPlace_Required_StringSchema(t *testing.T) {
	result := placeSearchBox(t, schema.String{Required: true}, nil)
	require.Contains(t, result, `required="true"`)
}

func TestPlace_Required_StringSchemaRequiredIf(t *testing.T) {
	result := placeSearchBox(t, schema.String{RequiredIf: "label is not empty"}, nil)
	require.Contains(t, result, `install requiredIf(condition:&#39;label is not empty&#39;)`)
}

func TestPlace_Required_OtherSchemaOption(t *testing.T) {
	result := placeSearchBox(t, schema.Any{}, mapof.Any{"required": true})
	require.Contains(t, result, `required="true"`)
}

func TestPlace_Required_OtherSchemaOptional(t *testing.T) {
	result := placeSearchBox(t, schema.Any{Required: true}, nil)
	require.NotContains(t, result, `required`)
}

func TestPlaceRequirement(t *testing.T) {

	test := func(element schema.Element, wantRequired bool, wantRequiredIf string) {
		t.Helper()
		required, requiredIf := placeRequirement(element)
		require.Equal(t, wantRequired, required, "required for %#v", element)
		require.Equal(t, wantRequiredIf, requiredIf, "required-if for %#v", element)
	}

	test(nil, false, "")
	test(schema.Object{}, false, "")
	test(schema.Object{Required: true}, true, "")
	test(schema.Object{RequiredIf: "a is b"}, false, "a is b")
	test(schema.String{}, false, "")
	test(schema.String{Required: true, RequiredIf: "a is b"}, true, "a is b")
	test(schema.Number{Required: true}, false, "")
	test(schema.Any{Required: true}, false, "")
}
