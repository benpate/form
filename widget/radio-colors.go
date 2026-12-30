package widget

import (
	"github.com/benpate/derp"
	"github.com/benpate/form"
	"github.com/benpate/html"
)

// RadioColors is a widget that displays a list of radio buttons for selecting a single value from a list.
type RadioColors struct{}

// View is a part of the Widget interface.
// It builds the HTML for viewing this element.
func (widget RadioColors) View(f *form.Form, e *form.Element, provider form.LookupProvider, value any, b *html.Builder) error {

	const location = "widget.RadioColors.View"

	// RULE: This widget cannot draw without a Form
	if f == nil {
		return derp.Internal(location, "Form must not be nil")
	}

	// RULE: This widget cannot draw without an Element
	if e == nil {
		return derp.Internal(location, "Element must not be nil")
	}

	// find the path and schema to use
	schemaElement := e.GetSchema(&f.Schema)
	valueString := e.GetString(value, &f.Schema)
	lookupCodes, _ := form.GetLookupCodes(e, schemaElement, provider)

	// Show the Label of the selected option
	drawValue(b, selectedCode(lookupCodes, valueString).Label)

	// A whiter shade of pale
	return nil
}

// Edit is a part of the Widget interface.
// It builds the HTML for editing this element.
func (widget RadioColors) Edit(f *form.Form, e *form.Element, provider form.LookupProvider, value any, b *html.Builder) error {

	const location = "widget.RadioColors.Edit"

	// RULE: This widget cannot draw without a Form
	if f == nil {
		return derp.Internal(location, "Form must not be nil")
	}

	// RULE: This widget cannot draw without an Element
	if e == nil {
		return derp.Internal(location, "Element must not be nil")
	}

	// Calculate the element's ID
	id := e.ID

	if id == "" {
		id = e.Path + "." + e.Type
	}

	// find the path and schema to use
	schemaElement := e.GetSchema(&f.Schema)
	valueString := e.GetString(value, &f.Schema)
	lookupCodes, _ := form.GetLookupCodes(e, schemaElement, provider)

	// Wrapper to display radio buttons in a row
	b.Span().Class("flex-row")

	// Start building a new tag
	for _, lookupCode := range lookupCodes {
		radioID := id + "." + lookupCode.Value

		label := b.Label(radioID).
			ID(radioID+".label").
			Class("flex-column", "flex-align-center")

		b.Div().Style("height: 36px", "width:32px", "border-radius:12px", "margin-bottom:8px", "background-color:"+lookupCode.Value).Close()

		radio := b.Input("radio", e.Path).
			ID(radioID).
			Value(lookupCode.Value).
			Aria("label", lookupCode.Label).
			Aria("description", lookupCode.Description).
			TabIndex("0").
			Style("margin:0", "padding:0")

		if lookupCode.Value == valueString {
			radio.Attr("checked", "true")
		}

		radio.Close()
		label.Close()
	}

	b.CloseAll()

	return nil
}

/***********************************
 * Widget Metadata
 ***********************************/

// ShowLabels is a part of the Widget interface.
// It returns TRUE if this widget requires labels to be displayed around it.
// For RadioColors widgets, labels are shown, so this always returns TRUE.
func (widget RadioColors) ShowLabels() bool {
	return true
}

// ShowDescriptions is a part of the Widget interface.
// It returns the position of the description for this widget,
// which is either "TOP", "BOTTOM", or "NONE".
func (widget RadioColors) ShowDescriptions() string {
	return "TOP"
}

// Encoding is a part of the Widget interface.
// It returns the encoding type for this widget.
// For RadioColors widgets, there is no special encoding,
// so this always returns an empty string.
func (widget RadioColors) Encoding(_ *form.Element) string {
	return ""
}
