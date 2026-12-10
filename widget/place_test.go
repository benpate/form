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
