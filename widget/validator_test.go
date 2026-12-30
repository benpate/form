package widget

import (
	"testing"

	"github.com/benpate/form"
	"github.com/benpate/rosetta/mapof"
	"github.com/stretchr/testify/require"
)

// editValidator renders one element and returns its editor HTML.
func editValidator(t *testing.T, element form.Element) string {

	UseAll()

	f := form.New(getTestSchema(), element)
	result, err := f.Editor(nil, testLookupProvider{})
	require.NoError(t, err)
	return result
}

// TestValidator_TextDefaultMethod installs the validator without a method, as it always has.
func TestValidator_TextDefaultMethod(t *testing.T) {

	result := editValidator(t, form.Element{
		Type:    "text",
		Path:    "other",
		Options: mapof.Template{"validator": "/.validate/other"},
	})

	require.Equal(t, `<div class="badge-container"><input name="other" id="other.text" tabIndex="0" type="text" data-script="install validator(url:&#39;/.validate/other&#39;)" value=""></div>`, result)
}

// TestValidator_TextMethod passes the validator-method option to the validator.
func TestValidator_TextMethod(t *testing.T) {

	result := editValidator(t, form.Element{
		Type:    "text",
		Path:    "other",
		Options: mapof.Template{"validator": "/.validate/other", "validator-method": "query"},
	})

	require.Contains(t, result, `data-script="install validator(url:&#39;/.validate/other&#39;, method:&#39;query&#39;)"`)
}

// TestValidator_Password installs the validator on a password field.
func TestValidator_Password(t *testing.T) {

	result := editValidator(t, form.Element{
		Type:    "password",
		Path:    "other",
		Options: mapof.Template{"validator": "/.validate/password", "validator-method": "query", "autocomplete": "new-password"},
	})

	require.Equal(t, `<div class="badge-container"><input type="password" name="other" id="other.password" tabIndex="0" autocomplete="new-password" data-script="install validator(url:&#39;/.validate/password&#39;, method:&#39;query&#39;)"></div>`, result)
}

// TestValidator_PasswordNone leaves a password field without a validator unchanged.
func TestValidator_PasswordNone(t *testing.T) {

	result := editValidator(t, form.Element{
		Type:    "password",
		Path:    "other",
		Options: mapof.Template{"minlength": 8},
	})

	require.Equal(t, `<input type="password" name="other" id="other.password" tabIndex="0" minlength="8">`, result)
}

// TestValidator_Template renders the validator URL against the object being edited.
func TestValidator_Template(t *testing.T) {

	UseAll()

	element := form.Element{
		Type:    "password",
		Path:    "other",
		Options: mapof.Template{"validator": "/.validate/password?id={{.id}}"},
	}

	f := form.New(getTestSchema(), element)
	result, err := f.Editor(mapof.Any{"id": "abc"}, testLookupProvider{})
	require.NoError(t, err)
	require.Contains(t, result, `url:&#39;/.validate/password?id=abc&#39;`)
}

// TestValidator_Quotes escapes a quote in the URL so that it cannot end the hyperscript string.
func TestValidator_Quotes(t *testing.T) {

	script, err := validatorScript(&form.Element{Options: mapof.Template{"validator": `/x'y`, "validator-method": `q'`}}, nil)

	require.NoError(t, err)
	require.Equal(t, `install validator(url:'/x\'y', method:'q\'')`, script)
}
