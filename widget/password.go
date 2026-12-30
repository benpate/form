package widget

import (
	"github.com/benpate/derp"
	"github.com/benpate/form"
	"github.com/benpate/html"
	"github.com/benpate/rosetta/convert"
)

// Password is a widget that creates a masked password input field.
type Password struct{}

// View generates the read-only HTML for this password field, masking the value.
func (widget Password) View(_ *form.Form, e *form.Element, _ form.LookupProvider, value any, b *html.Builder) error {

	const location = "widget.Password.View"

	// RULE: This widget cannot draw without an Element
	if e == nil {
		return derp.Internal(location, "Element must not be nil")
	}

	b.Div().Class("layout-value", e.Options.GetString("class", value)).InnerText("********").Close()
	return nil
}

// Edit generates the editable HTML for this password input field.
func (widget Password) Edit(_ *form.Form, e *form.Element, _ form.LookupProvider, value any, b *html.Builder) error {

	const location = "widget.Password.Edit"

	// RULE: This widget cannot draw without an Element
	if e == nil {
		return derp.Internal(location, "Element must not be nil")
	}

	if e.ID == "" {
		e.ID = e.Path + "." + e.Type
	}

	validator, err := validatorScript(e, value)

	if err != nil {
		return derp.Wrap(err, location, "Rendering validator")
	}

	if validator != "" {
		b.Div().Class("badge-container").EndBracket()
	}

	// Start building a new tag
	tag := b.Input("password", e.Path).
		ID(e.ID).
		Aria("label", e.Label).
		Aria("description", e.Description).
		TabIndex("0")

	if focus, ok := e.Options.GetBoolOK("focus", value); ok && focus {
		tag.Attr("autofocus", "true")
	}

	if placeholder := e.Options.GetString("placeholder", value); placeholder != "" {
		tag.Attr("placeholder", placeholder)
	}

	// Custom CSS style
	if style := e.Options.GetString("style", value); style != "" {
		tag.Attr("style", style)
	}

	// Password rules may not have a schema attached, so use options instead.
	if minlength := e.Options.GetInt("minlength", value); minlength > 0 {
		tag.Attr("minlength", convert.String(minlength))
	}

	if maxlength := e.Options.GetInt("maxlength", value); maxlength > 0 {
		tag.Attr("maxlength", convert.String(maxlength))
	}

	if pattern := e.Options.GetString("pattern", value); pattern != "" {
		tag.Attr("pattern", pattern)
	}

	if required := e.Options.GetBool("required", value); required {
		tag.Attr("required", "true")
	}

	if autocomplete := e.Options.GetString("autocomplete", value); autocomplete != "" {
		tag.Attr("autocomplete", autocomplete)

		if autocomplete == "off" {
			tag.Attr("data-1p-ignore", "true")
		}
	}

	if validator != "" {
		tag.Script(validator)
	}

	b.CloseAll()
	return nil
}

/***********************************
 * Widget Metadata
 ***********************************/

// ShowLabels is a part of the Widget interface.
// It indicates whether labels should be shown for this widget.
// For Password widgets, labels are shown, so this always returns TRUE.
func (widget Password) ShowLabels() bool {
	return true
}

// ShowDescriptions is a part of the Widget interface.
// It returns the position of the description for this widget,
// which is either "TOP", "BOTTOM", or "NONE".
func (widget Password) ShowDescriptions() string {
	return "BOTTOM"
}

// Encoding is a part of the Widget interface.
// It returns the encoding type for this widget.
// For Password widgets, there is no special encoding,
// so this always returns an empty string.
func (widget Password) Encoding(_ *form.Element) string {
	return ""
}
