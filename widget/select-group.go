package widget

import (
	"encoding/json"
	"strings"

	"github.com/benpate/derp"
	"github.com/benpate/form"
	"github.com/benpate/form/groupie"
	"github.com/benpate/html"
	"github.com/benpate/rosetta/schema"
	"github.com/benpate/rosetta/slice"
	"github.com/benpate/rosetta/sliceof"
)

// SelectGroup renders two linked select boxes
type SelectGroup struct{}

// View generates the read-only HTML for this select-group, showing the selected group.
func (widget SelectGroup) View(f *form.Form, e *form.Element, provider form.LookupProvider, value any, b *html.Builder) error {

	const location = "widget.SelectGroup.View"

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

	// Show the Group of the selected option
	drawValue(b, selectedCode(lookupCodes, valueString).Group)

	// Everybody needs a group to belong to
	return nil
}

// Edit generates the editable HTML for this select-group's parent select box.
func (widget SelectGroup) Edit(f *form.Form, e *form.Element, provider form.LookupProvider, value any, b *html.Builder) error {

	const location = "form.widgets.SelectGroup.Edit"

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

	if e, ok := schemaElement.(schema.Array); ok {
		schemaElement = e.Items
	}

	// Get all lookupCodes for this e...
	lookupCodes, _ := form.GetLookupCodes(e, schemaElement, provider)

	// Limit LookupCodes to ONLY the data we need.  No reason to send a HUGE file over JSON.
	lookupCodes = slice.Map(lookupCodes, func(lookupCode form.LookupCode) form.LookupCode {
		return form.LookupCode{
			Value: lookupCode.Value,
			Label: lookupCode.Label,
			Group: lookupCode.Group,
		}
	})

	// Clean up the element ID
	elementID := getElementID(e)

	selectBox := b.Container("select").
		ID(elementID).
		Name(e.Path).
		Aria("label", e.Label).
		Aria("description", e.Description).
		TabIndex("0")

	if err := widget.setChildWidget(f, e, lookupCodes, value, selectBox); err != nil {
		return derp.Wrap(err, location, "Unable to configure select-group widget.")
	}

	if isRequired(e, schemaElement, value) {
		selectBox.Attr("required", "true")
	}

	if focus, ok := e.Options.GetBoolOK("focus", value); ok && focus {
		selectBox.Attr("autofocus", "true")
	}

	// Allow null options if not required
	if (schemaElement != nil) && (!schemaElement.IsRequired()) {
		b.Container("option").Value("").InnerText("").Close()
	}

	g := groupie.New()
	for _, lookupCode := range lookupCodes {
		if g.Header(lookupCode.Group) {

			opt := b.Container("option").Value(lookupCode.Group)
			if valueString == lookupCode.Group {
				opt.Attr("selected", "true")
			}
			opt.InnerText(lookupCode.Group).Close()
		}
	}

	b.CloseAll()
	return nil
}

/***********************************
 * Widget Metadata
 ***********************************/

// ShowLabels is a part of the Widget interface.
// It returns TRUE if this widget requires labels to be displayed around it.
// For SelectGroup widgets, labels are shown, so this always returns TRUE.
func (widget SelectGroup) ShowLabels() bool {
	return true
}

// ShowDescriptions is a part of the Widget interface.
// It returns the position of the description for this widget,
// which is either "TOP", "BOTTOM", or "NONE".
func (widget SelectGroup) ShowDescriptions() string {
	return "BOTTOM"
}

// Encoding is a part of the Widget interface.
// It returns the encoding type for this widget.
// For SelectGroup widgets, there is no special encoding,
// so this always returns an empty string.
func (widget SelectGroup) Encoding(_ *form.Element) string {
	return ""
}

/***********************************
 * Internal Helpers
 ***********************************/

// setChildWidget wires this select box to the child named by the "children" option,
// embedding the LookupCodes as JSON so the browser can repopulate it on change.
func (widget SelectGroup) setChildWidget(f *form.Form, e *form.Element, lookupCodes sliceof.Object[form.LookupCode], value any, selectBox *html.Element) error {

	const location = "form.widget.SelectGroup.setChildWidget"

	// Locate child selectbox
	children := e.Options.GetString("children", value)

	if children == "" {
		return derp.Internal(location, "Unable to link child widget because 'children' value is empty", e)
	}

	// Get the value of the child selectbox
	childValue, err := f.Schema.Get(value, children)

	if err != nil {
		childValue = lookupCodes.First().Value
	}

	// Marshal the LookupCodes into JSON
	lookupJSONbytes, err := json.Marshal(lookupCodes)

	if err != nil {
		return derp.Wrap(err, location, "Unable to marshal lookupCodes into JSON", e)
	}

	// Construct parameters for the hyperscript behavior. The child value is stored data, so it
	// is quoted like the options; "children" comes from the trusted form definition.
	hyperscript := "install SelectGroup(" +
		"children: '" + children + "', " +
		"options:" + hyperscriptQuote(string(lookupJSONbytes)) + ", " +
		"value:" + hyperscriptQuote(form.FormatValue(childValue)) +
		")"

	// Add the behavior to the selectBox
	selectBox.Script(hyperscript)
	return nil
}

// hyperscriptQuote returns a single-quoted hyperscript string holding value, escaping the
// backslashes and quotes that would otherwise end the string early
func hyperscriptQuote(value string) string {
	value = strings.ReplaceAll(value, `\`, `\\`)
	value = strings.ReplaceAll(value, "'", `\'`)
	return "'" + value + "'"
}
