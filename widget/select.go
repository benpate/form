package widget

import (
	"strings"

	"github.com/benpate/derp"
	"github.com/benpate/form"
	"github.com/benpate/html"
	"github.com/benpate/rosetta/schema"
	"github.com/benpate/rosetta/slice"
)

// Select renders a select box widget
type Select struct{}

// View generates the read-only HTML for this select box, showing the selected label.
func (widget Select) View(f *form.Form, e *form.Element, provider form.LookupProvider, value any, b *html.Builder) error {

	const location = "widget.Select.View"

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
	valueString := valueOrDefault(f, e, value)
	lookupCodes, _ := form.GetLookupCodes(e, schemaElement, provider)

	// Show the Label of the selected option
	drawValue(b, selectedCode(lookupCodes, valueString).Label)

	// Chosen, one from many
	return nil
}

// Edit generates the editable HTML for this select box.
func (widget Select) Edit(f *form.Form, e *form.Element, provider form.LookupProvider, value any, b *html.Builder) error {

	const location = "widget.Select.Edit"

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
	valueSlice := valuesOrDefault(f, e, value)

	if e, ok := schemaElement.(schema.Array); ok {
		schemaElement = e.Items
	}

	// Get all lookupCodes for this e...
	lookupCodes, isWritable := form.GetLookupCodes(e, schemaElement, provider)

	elementID := e.ID

	if elementID == "" {
		elementID = "select-" + strings.ReplaceAll(e.Path, ".", "-")
	}

	selectBox := b.Container("select").
		ID(elementID).
		Name(e.Path).
		Aria("label", e.Label).
		Aria("description", e.Description).
		TabIndex("0")

	if isRequired(e, schemaElement, value) {
		selectBox.Attr("required", "true")
	}

	if focus, ok := e.Options.GetBoolOK("focus", value); ok && focus {
		selectBox.Attr("autofocus", "true")
	}

	// Support for writable lookup providers
	if isWritable {
		selectBox.Script(`on change if my value is '::NEWVALUE::' then 
			set newName to window.prompt("Add New Value")
			if newName is not null then 
				make an Option from newName, ("::NEWVALUE::" + newName), true, true called newOption 
				call me.add(newOption)
			end`)
	}

	// Allow null options if not required
	if (schemaElement != nil) && (!schemaElement.IsRequired()) {
		b.Container("option").Value("").InnerText("")
	}

	group := ""
	// Display all lookup codes
	for index, lookupCode := range lookupCodes {

		// Begin <optgroup> tags (if needed)
		if lookupCode.Group != group {
			group = lookupCode.Group
			b.Container("optgroup").Label(group).EndBracket()
		}

		// Render the <option> tag
		opt := b.Container("option").Value(lookupCode.Value)
		if slice.Contains(valueSlice, lookupCode.Value) {
			opt.Attr("selected", "true")
		}
		opt.InnerText(lookupCode.Label).Close()

		// Close the <optgroup> tag (if needed)
		if group != widget.groupValue(lookupCodes, index+1) {
			b.Close()
		}
	}

	// Support for writable lookup providers
	if isWritable {
		b.Container("option").
			Class("add-new").
			Value("::NEWVALUE::").
			InnerHTML("+ Add Another...").
			Close()
	}

	b.CloseAll()
	return nil
}

/***********************************
 * Widget Metadata
 ***********************************/

// ShowLabels is a part of the Widget interface.
// It returns TRUE if this widget requires labels to be displayed around it.
// For Select widgets, labels are shown, so this always returns TRUE.
func (widget Select) ShowLabels() bool {
	return true
}

// ShowDescriptions is a part of the Widget interface.
// It returns the position of the description for this widget,
// which is either "TOP", "BOTTOM", or "NONE".
func (widget Select) ShowDescriptions() string {
	return "BOTTOM"
}

// Encoding is a part of the Widget interface.
// It returns the encoding type for this widget.
// For Select widgets, there is no special encoding,
// so this always returns an empty string.
func (widget Select) Encoding(_ *form.Element) string {
	return ""
}

// groupValue returns the Group of the LookupCode at the given index,
// or an empty string when the index is out of range.
func (widget Select) groupValue(lookupCodes []form.LookupCode, index int) string {
	if index >= len(lookupCodes) {
		return ""
	}

	return lookupCodes[index].Group
}
