package widget

import (
	"time"

	"github.com/benpate/derp"
	"github.com/benpate/form"
	"github.com/benpate/html"
	"github.com/benpate/rosetta/convert"
	"github.com/benpate/rosetta/first"
	"github.com/benpate/rosetta/schema"
)

// TimePicker is a widget that creates a time input field.
type TimePicker struct{}

// View generates the read-only HTML for this time value.
func (widget TimePicker) View(f *form.Form, e *form.Element, _ form.LookupProvider, value any, b *html.Builder) error {

	const location = "widget.TimePicker.View"

	// RULE: This widget cannot draw without a Form
	if f == nil {
		return derp.Internal(location, "Form must not be nil")
	}

	// RULE: This widget cannot draw without an Element
	if e == nil {
		return derp.Internal(location, "Element must not be nil")
	}

	// find the path and schema to use
	valueString := e.GetString(value, &f.Schema)

	// TODO: LOW: Apply formatting options?
	b.Div().Class("layout-value", e.Options.GetString("class", value)).InnerText(valueString).Close()
	return nil
}

// Edit generates the editable HTML for this time input field.
func (widget TimePicker) Edit(f *form.Form, e *form.Element, _ form.LookupProvider, value any, b *html.Builder) error {

	const location = "widget.TimePicker.Edit"

	// RULE: This widget cannot draw without a Form
	if f == nil {
		return derp.Internal(location, "Form must not be nil")
	}

	// RULE: This widget cannot draw without an Element
	if e == nil {
		return derp.Internal(location, "Element must not be nil")
	}

	valueString := widget.getValue(e, &f.Schema, value)
	elementID := first.String(e.ID, "timepicker-"+e.Path)

	// Start building a new tag
	tag := b.Input("time", e.Path).
		ID(elementID).
		Value(valueString).
		TabIndex("0")

	if focus, ok := e.Options.GetBoolOK("focus", value); ok && focus {
		tag.Attr("autofocus", "true")
	}

	if defaultValue := e.Options.GetString("default", value); defaultValue != "" {

		if defaultValue == "now" {
			tag.Script(`on load if my value is "" then make a Date set my valueAsDate to it`)
		}
	}

	b.CloseAll()
	return nil
}

// getValue returns the element's value formatted as a time of day, or an empty
// string when the value cannot be read as a time.
func (widget TimePicker) getValue(e *form.Element, s *schema.Schema, value any) string {

	valueString := e.GetString(value, s)

	if result, ok := convert.TimeOk(valueString, time.Time{}); ok {
		return result.Format("15:04")
	}

	return valueString
}

/***********************************
 * Widget Metadata
 ***********************************/

// ShowLabels is a part of the Widget interface.
// It returns TRUE if this widget requires labels to be displayed around it.
// For TimePicker widgets, labels are shown, so this always returns TRUE.
func (widget TimePicker) ShowLabels() bool {
	return true
}

// ShowDescriptions is a part of the Widget interface.
// It returns the position of the description for this widget,
// which is either "TOP", "BOTTOM", or "NONE".
func (widget TimePicker) ShowDescriptions() string {
	return "BOTTOM"
}

// Encoding is a part of the Widget interface.
// It returns the encoding type for this widget.
// For TimePicker widgets, there is no special encoding,
// so this always returns an empty string.
func (widget TimePicker) Encoding(_ *form.Element) string {
	return ""
}
