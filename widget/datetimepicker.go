package widget

import (
	"strings"
	"time"

	"github.com/benpate/derp"
	"github.com/benpate/form"
	"github.com/benpate/html"
	"github.com/benpate/rosetta/convert"
	"github.com/benpate/rosetta/first"
	"github.com/benpate/rosetta/schema"
)

// DateTimePicker is a widget that creates a combined date-and-time input field.
type DateTimePicker struct{}

// View generates the read-only HTML for this date-time value.
func (widget DateTimePicker) View(f *form.Form, e *form.Element, _ form.LookupProvider, value any, b *html.Builder) error {

	const location = "widget.DateTimePicker.View"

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

// Edit generates the editable HTML for this date-time input field.
func (widget DateTimePicker) Edit(f *form.Form, e *form.Element, _ form.LookupProvider, value any, b *html.Builder) error {

	const location = "widget.DateTimePicker.Edit"

	// RULE: This widget cannot draw without a Form
	if f == nil {
		return derp.Internal(location, "Form must not be nil")
	}

	// RULE: This widget cannot draw without an Element
	if e == nil {
		return derp.Internal(location, "Element must not be nil")
	}

	valueString := widget.getValue(e, &f.Schema, value)
	elementID := first.String(e.ID, "datetimepicker-"+e.Path)

	// Start building a new tag
	tag := b.Input("datetime-local", e.Path).
		ID(elementID).
		Value(valueString).
		TabIndex("0")

	if focus, ok := e.Options.GetBoolOK("focus", value); ok && focus {
		tag.Attr("autofocus", "true")
	}

	// Mark the field required from its schema or its options, as the text widget does
	schemaElement := e.GetSchema(&f.Schema)
	scripts := make([]string, 0, 2)

	if isRequired(e, schemaElement, value) {
		tag.Attr("required", "true")
	}

	if requiredIf := requiredIfCondition(e, schemaElement, value); requiredIf != "" {
		scripts = append(scripts, "install requiredIf(condition:'"+requiredIf+"')")
	}

	// Fill an empty field with today's date when asked
	if e.Options.GetString("default", value) == "now" {
		scripts = append(scripts, `on load if my value is "" then make a Date set my valueAsDate to it`)
	}

	if len(scripts) > 0 {
		tag.Script(strings.Join(scripts, " "))
	}

	b.CloseAll()
	return nil
}

// getValue returns the element's value formatted for a datetime-local input, or
// an empty string when the value cannot be read as a time.
func (widget DateTimePicker) getValue(e *form.Element, s *schema.Schema, value any) string {

	valueString := e.GetString(value, s)

	if result, ok := convert.TimeOk(valueString, time.Time{}); ok {
		return result.Format("2006-01-02T15:04")
	}

	return ""
}

/***********************************
 * Widget Metadata
 ***********************************/

// ShowLabels is a part of the Widget interface.
// It returns TRUE if this widget requires labels to be displayed around it.
// For DateTimePicker widgets, labels are shown, so this always returns TRUE.
func (widget DateTimePicker) ShowLabels() bool {
	return true
}

// ShowDescriptions is a part of the Widget interface.
// It returns the position of the description for this widget,
// which is either "TOP", "BOTTOM", or "NONE".
func (widget DateTimePicker) ShowDescriptions() string {
	return "BOTTOM"
}

// Encoding is a part of the Widget interface.
// It returns the encoding type for this widget.
// For DateTimePicker widgets, there is no special encoding,
// so this always returns an empty string.
func (widget DateTimePicker) Encoding(_ *form.Element) string {
	return ""
}
