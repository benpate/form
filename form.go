package form

import (
	"net/url"
	"strings"

	"github.com/benpate/derp"
	"github.com/benpate/html"
	"github.com/benpate/rosetta/convert"
	"github.com/benpate/rosetta/schema"
	"github.com/benpate/rosetta/sliceof"
)

// Form defines all of the data for this JSON form.  This can be marshalled/unmarshalled
// as JSON, or entered directly into Go source code.
type Form struct {
	Schema  schema.Schema `json:"schema"`
	Element Element       `json:"form"`
	Options []string      `json:"options,omitempty"`
}

// New returns a fully initialized Form object (with all required values)
func New(schema schema.Schema, element Element, options ...string) Form {
	return Form{
		Schema:  schema,
		Element: element,
		Options: options,
	}
}

// Viewer creates an in-place form and executes its "Viewer" method
func Viewer(schema schema.Schema, element Element, value any, lookupProvider LookupProvider) (string, error) {
	form := New(schema, element)
	return form.Viewer(value, lookupProvider)
}

// Editor creates an in-place form and executes its "Editor" method
func Editor(schema schema.Schema, element Element, value any, lookupProvider LookupProvider, options ...string) (string, error) {
	form := New(schema, element, options...)
	return form.Editor(value, lookupProvider)
}

/***********************************
 * Drawing Methods
 ***********************************/

// Editor returns a fully populated HTML form for this Form
func (form *Form) Editor(value any, lookupProvider LookupProvider) (string, error) {
	builder := html.New()
	err := form.BuildEditor(value, lookupProvider, builder)
	return builder.String(), err
}

// Viewer returns a read-only HTML representation of this Form
func (form *Form) Viewer(value any, lookupProvider LookupProvider) (string, error) {
	builder := html.New()
	err := form.BuildViewer(value, lookupProvider, builder)
	return builder.String(), err
}

// BuildEditor generates an editable view of this form
func (form *Form) BuildEditor(value any, lookupProvider LookupProvider, builder *html.Builder) error {

	const location = "form.Form.BuildEditor"

	// RULE: A nil Form has nothing to draw
	if form == nil {
		return derp.Internal(location, "Form must not be nil")
	}

	return form.Element.Edit(form, lookupProvider, value, builder)
}

// BuildViewer generates a read-only view of this form
func (form *Form) BuildViewer(value any, lookupProvider LookupProvider, builder *html.Builder) error {

	const location = "form.Form.BuildViewer"

	// RULE: A nil Form has nothing to draw
	if form == nil {
		return derp.Internal(location, "Form must not be nil")
	}

	return form.Element.View(form, lookupProvider, value, builder)
}

/********************************
 * Data Update Methods
 ********************************/

// SetURLValues applies all of the data from the value map into the target object.  It writes only the
// fields that the Editor would draw, and returns a validation error naming the first field it cannot set.
func (form *Form) SetURLValues(object any, values url.Values, lookupProvider LookupProvider) error {

	const location = "form.Form.SetURLValues"

	// RULE: A nil Form has no fields to set
	if form == nil {
		return derp.Internal(location, "Form must not be nil")
	}

	// First, write the elements that no "show-if" governs, on themselves or a container above them.
	// This guarantees that values will be available when we start calculating what's visible (below)
	if err := form.setElementValues(&form.Element, object, values, lookupProvider, false, false); err != nil {
		return derp.Wrap(err, location, "Unable to set form values")
	}

	// Second, write the elements that ARE governed by a "show-if".
	// We do this so that dependent fields are calculated AFTER the parent fields are set.
	if err := form.setElementValues(&form.Element, object, values, lookupProvider, true, false); err != nil {
		return derp.Wrap(err, location, "Unable to set form values")
	}

	// Success
	return nil
}

// setElementValues writes the posted values for an element and everything inside it, during one
// pass of SetURLValues. insideShowIf is TRUE when a "show-if" on a container above it applies.
func (form *Form) setElementValues(element *Element, object any, values url.Values, lookupProvider LookupProvider, secondPass bool, insideShowIf bool) error {

	const location = "form.Form.setElementValues"

	// RULE: Never update read-only fields, or anything inside them
	if element.ReadOnly {
		return nil
	}

	// RULE: Never update fields that the form's options remove, or anything inside them
	if !form.isShownByOptions(element, object) {
		return nil
	}

	// RULE: Never update fields that a "show-if" hides, or anything inside them
	if element.Options.GetString("show-if", object) != "" {

		// The first pass skips everything under a "show-if"
		if !secondPass {
			return nil
		}

		visible, err := element.isInputVisible(&form.Schema, object)

		if err != nil {
			return derp.Wrap(err, location, "Unable to evaluate show-if expression")
		}

		if !visible {
			return nil
		}

		insideShowIf = true
	}

	// Write this element in pass 1 if no "show-if" covers it, in pass 2 if one does
	if insideShowIf == secondPass {
		if err := form.setElementValue(element, object, values, lookupProvider); err != nil {
			return derp.Wrap(err, location, "Unable to set element value", element.Path)
		}
	}

	// Write the values of everything inside it
	for index := range element.Children {
		if err := form.setElementValues(&element.Children[index], object, values, lookupProvider, secondPass, insideShowIf); err != nil {
			return derp.Wrap(err, location, "Unable to set child values", index)
		}
	}

	// Success
	return nil
}

// isShownByOptions returns FALSE when a "show-if-option" or "hide-if-option" removes this
// element from the form, using the same Form options that the layout widgets read.
func (form *Form) isShownByOptions(element *Element, object any) bool {

	// RULE: A "show-if-option" removes the element unless its Form option is TRUE
	if token := element.Options.GetString("show-if-option", object); token != "" {
		if !form.OptionBool(token) {
			return false
		}
	}

	// RULE: A "hide-if-option" removes the element when its Form option is TRUE
	if token := element.Options.GetString("hide-if-option", object); token != "" {
		if form.OptionBool(token) {
			return false
		}
	}

	// All systems go
	return true
}

// setElementValue writes one element's posted value into the object, through its widget when the
// widget is a URLValueSetter, and through the schema otherwise.  A refused value is a validation error.
func (form *Form) setElementValue(element *Element, object any, values url.Values, lookupProvider LookupProvider) error {

	const location = "form.Form.setElementValue"

	// RULE: An element without a path holds no value
	if element.Path == "" {
		return nil
	}

	// Try to replace new lookup codes (if needed)
	newValue, updated, err := element.replaceNewLookup(lookupProvider, values.Get(element.Path))

	if err != nil {
		return derp.Wrap(err, location, "Unable to write new lookup value")
	}

	if updated {
		values[element.Path] = []string{newValue}
	}

	// Get the Widget associated with this Element
	widget, err := element.Widget()

	if err != nil {
		return derp.Wrap(err, location, "Unable to locate widget for element", element)
	}

	// If this element has a custom `SetURLValues` function, then
	// use that instead of the default value
	if setter, isSetter := widget.(URLValueSetter); isSetter {

		if err := setter.SetURLValue(form, element, object, values); err != nil {
			return invalidValue(element, err)
		}

		return nil
	}

	// Update the original object with the new value
	if err := form.Schema.Set(object, element.Path, form.schemaSafeValue(element.Path, values)); err != nil {

		// RULE: Report only a field the schema defines and the request sent (see AGENTS.md)
		if form.isReportable(element.Path, values) {
			return invalidValue(element, err)
		}
	}

	// Success
	return nil
}

// schemaSafeValue shapes a posted url.Values entry for schema.Set.  url.Values holds a
// plain []string, but rosetta validates Array schemas through its ArrayGetterSetter
// interface, which the builtin slice does not implement (multi-value widgets like
// multiselect and check-button-group post these).  Wrapping Array-typed paths in a
// *sliceof.String bridges the two; all other paths pass through unchanged.  A path with
// no posted values wraps an empty slice, so un-checking every option clears the array.
func (form *Form) schemaSafeValue(path string, values url.Values) any {

	if element, ok := form.Schema.GetElement(path); ok {
		if _, isArray := element.(schema.Array); isArray {
			result := sliceof.String(values[path])
			return &result
		}
	}

	return values[path]
}

// invalidValue returns a validation error for a value this element could not set, naming the
// field by its label.  It never repeats the posted value, and keeps the cause as a detail.
func invalidValue(element *Element, err error) error {

	const location = "form.invalidValue"

	label := element.Label

	if label == "" {
		label = element.Path
	}

	// RULE: Only a validation error is written for people; anything else gets a generic reason
	if !derp.IsValidation(err) {
		return derp.Validation(label+": Value is not valid", location, element.Path, derp.RootMessage(err))
	}

	// rosetta prefixes its own message with the path, which the label replaces
	reason := strings.TrimPrefix(derp.RootMessage(err), element.Path+": ")
	return derp.Validation(label+": "+reason, location, element.Path)
}

// isReportable returns TRUE if a refused value at this path is reported: the schema defines the path,
// and the request sent it.  An Array path always counts, because a browser sends nothing when none is checked.
func (form *Form) isReportable(path string, values url.Values) bool {

	// RULE: A field the schema does not define is read by a later step, such as a password
	element, ok := form.Schema.GetElement(path)

	if !ok {
		return false
	}

	// RULE: An Array with nothing checked sends no key at all
	if _, isArray := element.(schema.Array); isArray {
		return true
	}

	// RULE: Browsers leave out unchecked and disabled inputs, which are not errors
	if !values.Has(path) {
		return false
	}

	// RULE: A blank number field that is not required keeps the stored number
	if isBlankNumber(element, values.Get(path)) {
		return false
	}

	return true
}

// isBlankNumber returns TRUE if the value is empty and the element is an Integer or Number that is not required.
func isBlankNumber(element schema.Element, value string) bool {

	if value != "" {
		return false
	}

	switch typed := element.(type) {
	case schema.Integer:
		return !typed.Required
	case schema.Number:
		return !typed.Required
	}

	return false
}

// Encoding returns the "enctype" attribute for the form.
// Default is ""
func (form *Form) Encoding() string {

	// RULE: A nil Form has no widgets to ask
	if form == nil {
		return ""
	}

	return form.Element.Encoding()
}

// OptionString returns the string value of a Form option.
func (form *Form) OptionString(name string) string {

	// RULE: A nil Form has no options
	if form == nil {
		return ""
	}

	for _, option := range form.Options {
		if strings.HasPrefix(option, name+":") {
			return strings.TrimPrefix(option, name+":")
		}
	}
	return ""
}

// OptionInt returns the integer value of a Form option.
func (form *Form) OptionInt(name string) int {

	// RULE: A nil Form has no options
	if form == nil {
		return 0
	}

	for _, option := range form.Options {
		if strings.HasPrefix(option, name+":") {
			optionString := strings.TrimPrefix(option, name+":")
			optionString = strings.TrimSpace(optionString)
			return convert.Int(optionString)
		}
	}

	return 0
}

// OptionBool returns the boolean value of a Form option.
func (form *Form) OptionBool(name string) bool {

	// RULE: A nil Form has no options
	if form == nil {
		return false
	}

	for _, option := range form.Options {
		if strings.HasPrefix(option, name+":") {
			optionString := strings.TrimPrefix(option, name+":")
			optionString = strings.TrimSpace(optionString)
			return convert.Bool(optionString)
		}
	}

	return false
}
