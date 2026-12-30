package widget

import (
	"testing"

	"github.com/benpate/form"
	"github.com/benpate/rosetta/mapof"
	"github.com/stretchr/testify/require"
)

func TestToggle_View(t *testing.T) {

	UseAll()

	f := form.New(
		getTestSchema(),
		form.Element{
			Type:    "toggle",
			Path:    "terms",
			Options: mapof.Template{"true-text": "Agreed", "false-text": "Not agreed"},
		},
	)

	check := func(terms string, expected string) {
		t.Helper()
		result, err := f.Viewer(&mapof.Any{"terms": terms}, testLookupProvider{})
		require.NoError(t, err)
		require.Equal(t, expected, result)
	}

	check("true", `<div class="layout-value">Agreed</div>`)
	check("false", `<div class="layout-value">Not agreed</div>`)
}

func TestToggle_Edit(t *testing.T) {

	UseAll()

	f := form.New(
		getTestSchema(),
		form.Element{
			Type: "toggle",
			Path: "terms",
		},
	)

	value := mapof.Any{
		"terms": "true",
	}

	result, err := f.Editor(&value, testLookupProvider{})
	expected := `<span id="toggle-terms-true" data-script="install toggle " name="terms" value="true"></span>`

	require.Nil(t, err)
	require.Equal(t, expected, result)
}
