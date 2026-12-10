package form

import (
	"errors"
	"fmt"
	"net/url"
	"testing"

	"github.com/benpate/derp"
	"github.com/benpate/rosetta/mapof"
	"github.com/benpate/rosetta/schema"
	"github.com/stretchr/testify/require"
)

func TestInvalidValue(t *testing.T) {

	// invalidValue confirms the message a person reads, and that the result is a validation error
	invalid := func(element Element, cause error, expected string) {
		t.Helper()
		err := invalidValue(&element, cause)
		require.True(t, derp.IsValidation(err), "%v", err)
		require.Equal(t, expected, derp.RootMessage(err))
	}

	date := Element{Label: "Date", Path: "startDate"}

	invalid(date, derp.Validation("startDate: Value is required"), "Date: Value is required")
	invalid(date, derp.Validation("Value is required"), "Date: Value is required")
	invalid(date, derp.Wrap(derp.Validation("startDate: Value is required"), "outer", "Wrapped"), "Date: Value is required")
	invalid(date, derp.Validation("endDate: Value is required"), "Date: endDate: Value is required")
	invalid(date, derp.Internal("schema.setProperty", "Target Object must be a StringSetter"), "Date: Value is not valid")
	invalid(date, errors.New("plain error"), "Date: Value is not valid")
	invalid(Element{Path: "startDate"}, derp.Validation("startDate: Value is required"), "startDate: Value is required")

	t.Run("the cause of a generic message is kept as a detail", func(t *testing.T) {
		err := invalidValue(&date, derp.Internal("x", "Target Object must be a StringSetter", "posted-value"))

		derpError := derp.Error{}
		require.True(t, errors.As(err, &derpError))
		require.Equal(t, []any{"form.invalidValue", "startDate", "Target Object must be a StringSetter"}, derpError.Details)
	})
}

// invalidValueTestForm returns a form with a required Date, an optional End Date, and a labelled Title
func invalidValueTestForm() Form {

	useTestWidget()

	return New(
		schema.New(schema.Object{Properties: schema.ElementMap{
			"label":     schema.String{Required: true},
			"color":     schema.String{Enum: []string{"RED", "BLUE"}},
			"startDate": schema.String{Required: true},
			"endDate":   schema.String{},
			"channels":  schema.Array{Items: schema.String{}, Required: true},
			"rank":      schema.Integer{},
			"zoom":      schema.Integer{Required: true},
			"price":     schema.Number{},
		}}),
		Element{Type: "test", Children: []Element{
			{Type: "test", Path: "label", Label: "Title"},
			{Type: "test", Path: "color", Label: "Color"},
			{Type: "test", Path: "startDate", Label: "Date"},
			{Type: "test", Path: "endDate", Label: "End Date"},
			{Type: "test", Path: "rank", Label: "Rank"},
			{Type: "test", Path: "zoom", Label: "Zoom"},
			{Type: "test", Path: "price", Label: "Price"},
		}},
	)
}

// requireNoSecret requires that no message or detail anywhere in the error chain contains secret
func requireNoSecret(t *testing.T, err error, secret string) {
	t.Helper()

	for current := err; current != nil; current = errors.Unwrap(current) {
		require.NotContains(t, current.Error(), secret)

		derpError := derp.Error{}
		if errors.As(current, &derpError) {
			for _, detail := range derpError.Details {
				require.NotContains(t, fmt.Sprint(detail), secret)
			}
		}
	}
}

func TestSetURLValues_InvalidValue(t *testing.T) {

	t.Run("an empty required field is reported by its label", func(t *testing.T) {
		form := invalidValueTestForm()
		object := mapof.Any{"label": "Old", "startDate": "2020-05-06"}

		err := form.SetURLValues(&object, url.Values{"label": {"New"}, "startDate": {""}}, nil)

		require.True(t, derp.IsValidation(err), "%v", err)
		require.Equal(t, "Date: Value is required", derp.RootMessage(err))
		require.Equal(t, "New", object["label"], "a field before it is applied")
		require.Equal(t, "2020-05-06", object["startDate"], "the refused field keeps its old value")
	})

	t.Run("the first refused field is the one reported", func(t *testing.T) {
		form := invalidValueTestForm()
		object := mapof.Any{}

		err := form.SetURLValues(&object, url.Values{"label": {""}, "color": {"GREEN"}, "startDate": {""}}, nil)

		require.True(t, derp.IsValidation(err), "%v", err)
		require.Equal(t, "Title: Value is required", derp.RootMessage(err))
	})

	t.Run("an optional field can be cleared", func(t *testing.T) {
		form := invalidValueTestForm()
		object := mapof.Any{"label": "Title", "startDate": "2020-05-06", "endDate": "2020-05-07"}

		require.NoError(t, form.SetURLValues(&object, url.Values{"label": {"Title"}, "startDate": {"2020-05-06"}, "endDate": {""}}, nil))
		require.Equal(t, "", object.GetString("endDate"))
	})

	t.Run("a field that was not sent is not refused", func(t *testing.T) {
		form := invalidValueTestForm()
		object := mapof.Any{"startDate": "2020-05-06"}

		require.NoError(t, form.SetURLValues(&object, url.Values{"label": {"Title"}}, nil))
		require.Equal(t, "2020-05-06", object["startDate"])
	})

	t.Run("a field the schema does not define is left for a later step", func(t *testing.T) {
		useTestWidget()
		form := New(invalidValueTestForm().Schema, Element{Type: "test", Children: []Element{
			{Type: "test", Path: "label", Label: "Title"},
			{Type: "test", Path: "new_password", Label: "Your Password"},
		}})
		object := mapof.Any{}

		require.NoError(t, form.SetURLValues(&object, url.Values{"label": {"Title"}, "new_password": {"secret"}}, nil))
		require.Equal(t, "Title", object["label"])
		require.NotContains(t, object, "new_password")
	})

	t.Run("a blank number keeps its value unless it is required", func(t *testing.T) {
		form := invalidValueTestForm()
		object := mapof.Any{"label": "Title", "startDate": "2026-12-09", "rank": 3, "zoom": 9}

		err := form.SetURLValues(&object, url.Values{"rank": {""}, "zoom": {""}}, nil)

		require.True(t, derp.IsValidation(err), "%v", err)
		require.Equal(t, "Zoom: Value must be an integer", derp.RootMessage(err))
		require.Equal(t, 3, object["rank"])
	})

	t.Run("a blank optional number on its own is not refused", func(t *testing.T) {
		form := invalidValueTestForm()
		object := mapof.Any{"rank": 3, "price": 1.5}

		require.NoError(t, form.SetURLValues(&object, url.Values{"rank": {""}, "price": {""}}, nil))
		require.Equal(t, 3, object["rank"])
		require.Equal(t, 1.5, object["price"])
	})

	t.Run("a number that is not blank is still refused", func(t *testing.T) {
		form := invalidValueTestForm()
		object := mapof.Any{"rank": 3}

		err := form.SetURLValues(&object, url.Values{"rank": {"high"}}, nil)

		require.Equal(t, "Rank: Value must be an integer", derp.RootMessage(err))
		require.Equal(t, 3, object["rank"])
	})

	t.Run("a refused value is never repeated in the error", func(t *testing.T) {
		form := invalidValueTestForm()
		object := mapof.Any{}
		secret := "hunter2-hunter2-hunter2"

		err := form.SetURLValues(&object, url.Values{"label": {"Title"}, "color": {secret}, "startDate": {"2026-12-09"}}, nil)

		require.True(t, derp.IsValidation(err), "%v", err)
		requireNoSecret(t, err, secret)
	})
}

func TestIsReportable(t *testing.T) {

	form := invalidValueTestForm()

	require.True(t, form.isReportable("label", url.Values{"label": {"x"}}))
	require.True(t, form.isReportable("label", url.Values{"label": {""}}), "an empty value was still sent")
	require.True(t, form.isReportable("label", url.Values{"label": {}}))
	require.False(t, form.isReportable("label", url.Values{}))
	require.False(t, form.isReportable("label", nil))
	require.True(t, form.isReportable("channels", url.Values{}), "an Array with nothing checked sends nothing")
	require.False(t, form.isReportable("new_password", url.Values{"new_password": {"secret"}}), "a later step reads it")
	require.False(t, form.isReportable("rank", url.Values{"rank": {""}}), "a blank optional number")
	require.True(t, form.isReportable("rank", url.Values{"rank": {"x"}}))
	require.True(t, form.isReportable("zoom", url.Values{"zoom": {""}}), "a blank required number")
}

func TestIsBlankNumber(t *testing.T) {
	require.True(t, isBlankNumber(schema.Integer{}, ""))
	require.True(t, isBlankNumber(schema.Number{}, ""))
	require.False(t, isBlankNumber(schema.Integer{Required: true}, ""))
	require.False(t, isBlankNumber(schema.Number{Required: true}, ""))
	require.False(t, isBlankNumber(schema.Integer{}, "0"))
	require.False(t, isBlankNumber(schema.Integer{}, " "))
	require.False(t, isBlankNumber(schema.String{}, ""))
	require.False(t, isBlankNumber(schema.Boolean{}, ""))
	require.False(t, isBlankNumber(nil, ""))
}
