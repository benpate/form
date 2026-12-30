package widget

import (
	"strings"

	"github.com/benpate/derp"
	"github.com/benpate/form"
	"github.com/benpate/html"
	"github.com/benpate/rosetta/slice"
)

// CheckButton renders a fancy checkbox widget that looks like a button
type CheckButton struct{}

// View generates the read-only HTML for this check-button (which is nothing).
func (widget CheckButton) View(_ *form.Form, _ *form.Element, _ form.LookupProvider, _ any, _ *html.Builder) error {
	return nil
}

// Edit generates the editable HTML for this check-button.
func (widget CheckButton) Edit(f *form.Form, e *form.Element, _ form.LookupProvider, value any, b *html.Builder) error {

	const location = "widget.CheckButton.Edit"

	// RULE: This widget cannot draw without a Form
	if f == nil {
		return derp.Internal(location, "Form must not be nil")
	}

	// RULE: This widget cannot draw without an Element
	if e == nil {
		return derp.Internal(location, "Element must not be nil")
	}

	// Collect values to use in the Widget
	valueSlice := e.GetSliceOfString(value, &f.Schema)
	elementValue := e.Options.GetString("value", value)
	id := "checkbutton-" + strings.ReplaceAll(e.Path, ".", "-") + "-" + elementValue

	// Build the widget HTML
	b.Label(id).ID("label-" + id).Class("checkbutton")

	if icon := e.Options.GetString("icon", value); icon != "" {
		b.I().Class("margin-horizontal", "bi", "bi-"+icon).Style("font-size:32px;").Close()
	}

	b.Div().Class("flex-column")
	b.Div().Class("bold").InnerText(e.Label).Close()
	b.Div().Class("text-sm", "text-gray").InnerText(e.Description).Close()

	checkbox := b.Input("checkbox", e.Path)
	checkbox.
		ID(id).
		Value(elementValue).
		Class(e.Options.GetString("class", value)).
		Script(e.Options.GetString("script", value)).
		Aria("label", e.Label).
		Aria("description", e.Description).
		TabIndex("0")

	if slice.Contains(valueSlice, elementValue) {
		checkbox.Attr("checked", "true")
	}

	if disabled := e.Options.GetBool("disabled", value); disabled {
		checkbox.Attr("disabled", "true")
	}

	b.CloseAll()
	return nil
}

/***********************************
 * Widget Metadata
 ***********************************/

// ShowLabels is a part of the Widget interface.
// It returns TRUE if this widget requires labels to be displayed around it.
// For CheckButton widgets, the label is drawn inside the button, so this always returns FALSE.
func (widget CheckButton) ShowLabels() bool {
	return false
}

// ShowDescriptions is a part of the Widget interface.
// It returns the position of the description for this widget,
// which is either "TOP", "BOTTOM", or "NONE".
func (widget CheckButton) ShowDescriptions() string {
	return "NONE"
}

// Encoding is a part of the Widget interface.
// It returns the encoding type for this widget.
// For CheckButton widgets, there is no special encoding,
// so this always returns an empty string.
func (widget CheckButton) Encoding(_ *form.Element) string {
	return ""
}
