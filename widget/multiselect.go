package widget

import (
	"strings"

	"github.com/benpate/derp"
	"github.com/benpate/form"
	"github.com/benpate/form/groupie"
	"github.com/benpate/html"
	"github.com/benpate/rosetta/compare"
	"github.com/benpate/rosetta/convert"
	"github.com/benpate/rosetta/first"
	"github.com/benpate/rosetta/slice"
)

// Multiselect is a widget that lets the User choose several values from a list of options.
type Multiselect struct{}

// View generates the read-only HTML for this multiselect, listing the selected labels.
func (widget Multiselect) View(f *form.Form, e *form.Element, provider form.LookupProvider, value any, b *html.Builder) error {

	const location = "widget.Multiselect.View"

	// RULE: This widget cannot draw without a Form
	if f == nil {
		return derp.Internal(location, "Form must not be nil")
	}

	// RULE: This widget cannot draw without an Element
	if e == nil {
		return derp.Internal(location, "Element must not be nil")
	}

	schemaElement := e.GetSchema(&f.Schema)
	valueSlice := e.GetSliceOfString(value, &f.Schema)
	lookupCodes, _ := form.GetLookupCodes(e, schemaElement, provider)

	var text strings.Builder

	group := groupie.New()
	first := true

	// Collect each group header, along with the Label of every selected option
	for _, lookupCode := range lookupCodes {

		if group.Header(lookupCode.Group) {
			text.WriteString(lookupCode.Group + ": ")
		}

		if slice.Contains(valueSlice, lookupCode.Value) {

			if first {
				first = false
			} else {
				text.WriteString(", ")
			}

			text.WriteString(lookupCode.Label)
		}
	}

	// Draw the whole list at once, so that it is escaped as text
	drawValue(b, text.String())

	// Many are called, but few are chosen
	return nil
}

// Edit generates the editable HTML for this multiselect.
func (widget Multiselect) Edit(f *form.Form, e *form.Element, provider form.LookupProvider, value any, b *html.Builder) error {

	const location = "widget.Multiselect.Edit"

	// RULE: This widget cannot draw without a Form
	if f == nil {
		return derp.Internal(location, "Form must not be nil")
	}

	// RULE: This widget cannot draw without an Element
	if e == nil {
		return derp.Internal(location, "Element must not be nil")
	}

	if e.ReadOnly {
		return Multiselect{}.View(f, e, provider, value, b)
	}

	// find the path and schema to use
	schemaElement := e.GetSchema(&f.Schema)

	sortable, _ := e.Options.GetBoolOK("sort", value)
	maxHeight := first.String(e.Options.GetString("maxHeight", value), "300")

	// Get all options for this element...
	options, _ := form.GetLookupCodes(e, schemaElement, provider)

	b.Div().Class("multiselect").Script("install multiselect(sort:" + convert.String(sortable) + ")")
	b.Div().Class("options").Style("max-height:" + maxHeight + "px")

	elementID := e.ID

	if elementID == "" {
		elementID = "multiselect-" + e.Path
	}

	group := groupie.New()

	for _, option := range options {

		if group.Header(option.Group) {
			if option.Group != "" {
				b.Div().Class("multiselect-header").InnerText(option.Group).Close()
			}
		}

		optionID := elementID + "-" + option.Value

		b.Label(optionID)

		input := b.Input("checkbox", e.Path).ID(optionID).Value(option.Value) // nolint:scopeguard b.Input has a side effect

		if valueSlice := e.GetSliceOfString(value, &f.Schema); compare.Contains(valueSlice, option.Value) {
			input.Attr("checked", "true")
		}

		b.Close() // input

		b.Div()
		b.Div().InnerText(option.Label).Close()

		if option.Description != "" {
			b.Div().Class("text-sm", "gray50").InnerText(option.Description).Close()
		}
		b.Close() // div
		b.Close() // label
	}

	// TODO: LOW: Add support for WritableLookupProvider

	b.Close() // .options

	// Buttons
	if sortable {
		b.Div().Class("buttons").EndBracket()
		b.Button().Type("button").Data("sort", "up").InnerText("△").Close()
		b.Button().Type("button").Data("sort", "down").InnerText("▽").Close()
		b.Close()
	}

	b.CloseAll()
	return nil
}

/***********************************
 * Widget Metadata
 ***********************************/

// ShowLabels is a part of the Widget interface.
// It returns TRUE if this widget requires labels to be displayed around it.
// For Multiselect widgets, labels are shown, so this always returns TRUE.
func (widget Multiselect) ShowLabels() bool {
	return true
}

// ShowDescriptions is a part of the Widget interface.
// It returns the position of the description for this widget,
// which is either "TOP", "BOTTOM", or "NONE".
func (widget Multiselect) ShowDescriptions() string {
	return "BOTTOM"
}

// Encoding is a part of the Widget interface.
// It returns the encoding type for this widget.
// For Multiselect widgets, there is no special encoding,
// so this always returns an empty string.
func (widget Multiselect) Encoding(_ *form.Element) string {
	return ""
}
