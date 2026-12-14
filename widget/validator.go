package widget

import (
	"github.com/benpate/derp"
	"github.com/benpate/form"
)

// validatorScript returns the hyperscript that installs the remote validator named by an
// Element's `validator` and `validator-method` options, or "" when it names none.
func validatorScript(e *form.Element, value any) (string, error) {

	const location = "widget.validatorScript"

	// The validator URL is usually an option template naming the object being edited
	url, err := e.Options.Evaluate("validator", value)

	if err != nil {
		return "", derp.Wrap(err, location, "Unable to render validator URL")
	}

	if url == "" {
		return "", nil
	}

	// RULE: Without a method, the validator sends its value in the query string of a GET
	method := e.Options.GetString("validator-method", value)

	if method == "" {
		return "install validator(url:" + hyperscriptQuote(url) + ")", nil
	}

	return "install validator(url:" + hyperscriptQuote(url) + ", method:" + hyperscriptQuote(method) + ")", nil
}
