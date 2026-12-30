package form

import (
	"strings"

	"github.com/benpate/derp"
	"github.com/benpate/exp"
	"github.com/benpate/html"
	"github.com/benpate/rosetta/convert"
	"github.com/benpate/rosetta/mapof"
	"github.com/benpate/rosetta/schema"
)

// Element defines a single form element, or a nested form layout.  It can be serialized to and from a database.
type Element struct {
	Type        string         `json:"type"`                  // The kind of form element
	ID          string         `json:"id"`                    // The ID of the element (needed by some widgets)
	Path        string         `json:"path"`                  // Path to the data value displayed in for this form element
	Label       string         `json:"label,omitempty"`       // Short label to be displayed on the form element
	Description string         `json:"description,omitempty"` // Longer description text to be displayed on the form element
	Options     mapof.Template `json:"options,omitempty"`     // Additional custom properties defined by individual widgets, whose strings may be templates
	Children    []Element      `json:"children,omitempty"`    // Array of sub-form elements that may be displayed depending on the kind.
	ReadOnly    bool           `json:"readOnly,omitempty"`    // If true, then this element is read-only
}

// NewElement returns a fully populated Element object.
func NewElement() Element {
	return Element{
		Options:  mapof.NewTemplate(),
		Children: make([]Element, 0),
	}
}

// Edit returns an HTML form that can edit this element.
func (element *Element) Edit(form *Form, lookupProvider LookupProvider, value any, b *html.Builder) error {

	const location = "form.Element.Edit"

	// RULE: A nil Element has nothing to draw
	if element == nil {
		return derp.Internal(location, "Element must not be nil")
	}

	// If this value is read only, then `View` its contents.
	if element.ReadOnly {
		return element.View(form, lookupProvider, value, b)
	}

	widget, err := element.Widget()

	if err != nil {
		return err
	}

	return widget.Edit(form, element, lookupProvider, value, b)
}

// View returns static HTML that displays the value of this element.
func (element *Element) View(form *Form, lookupProvider LookupProvider, value any, b *html.Builder) error {

	const location = "form.Element.View"

	// RULE: A nil Element has nothing to draw
	if element == nil {
		return derp.Internal(location, "Element must not be nil")
	}

	widget, err := element.Widget()

	if err != nil {
		return err
	}

	return widget.View(form, element, lookupProvider, value, b)

}

// Encoding returns the form encoding required by this widget.
func (element *Element) Encoding() string {

	if widget, err := element.Widget(); err == nil {
		return widget.Encoding(element)
	}

	return ""
}

// Widget retrieves the specific widget object for this Element
func (element *Element) Widget() (Widget, error) {

	const location = "form.Element.Widget"

	// RULE: A nil Element has no type to look up
	if element == nil {
		return nil, derp.Internal(location, "Element must not be nil")
	}

	widget := registry[element.Type]

	// RULE: A widget that is missing from the registry, or was registered as nil, cannot draw
	if widget == nil {
		return nil, derp.Internal(location, "Unrecognized form widget", element)
	}

	return widget, nil
}

// IsEmpty returns TRUE if the element is not defined
func (element Element) IsEmpty() bool {
	return element.Type == ""
}

// GetSchema finds and returns the schema.Element associated with this Element path
func (element *Element) GetSchema(s *schema.Schema) schema.Element {

	// RULE: A nil Element has no path to look up
	if element == nil {
		return nil
	}

	// If there is a schema, use it to get the value
	if s != nil {
		schemaElement, _ := s.GetElement(element.Path)
		return schemaElement
	}

	return nil
}

// isInputVisible returns TRUE if this element is visible on the form.
// This is also used to determine which elements should be updated when calling
// SetURLValues
func (element *Element) isInputVisible(s *schema.Schema, value any) (bool, error) {

	// RULE: ReadOnly elements are not "visible" in the form
	if element.ReadOnly {
		return false, nil
	}

	// Collect the "show-if" property of the form element
	showIf := element.Options.GetString("show-if", value)

	// RULE: if there is no "show-if" option, then the input is always visible
	if showIf == "" {
		return true, nil
	}

	// Parse the "show-if" text into a valid expression
	expression := exp.Parse(showIf)

	// If the data matches the expression then the input is visible
	visible, err := s.Match(value, expression)

	// RULE: An expression that cannot be evaluated means the input is not visible.
	// A missing value (e.g. an unchecked checkbox) is a normal state, not an error.
	if err != nil {
		return false, nil
	}

	// Success
	return visible, nil
}

// replaceNewLookup writes a newly-entered "::NEWVALUE::" option into its
// WritableLookupGroup, returning the stored value and whether it was written.
func (element Element) replaceNewLookup(lookupProvider LookupProvider, value string) (string, bool, error) {

	const location = "form.Element.replaceNewLookup"

	// RULE: value MUST match the ::NEWVALUE:: new item identifier
	if !strings.HasPrefix(value, NewItemIdentifier) {
		return value, false, nil
	}

	// RULE: Only an element with a lookup provider takes new values; elsewhere the sentinel is plain text
	groupName := element.Options.GetString("provider", nil)

	if groupName == "" {
		return value, false, nil
	}

	// RULE: A new value must have a name, whether or not it can be written
	newName := strings.TrimPrefix(value, NewItemIdentifier)

	if strings.TrimSpace(newName) == "" {
		return value, false, derp.Validation("New value must have a name", element.Path)
	}

	// RULE: lookupProvider must not be nil
	if lookupProvider == nil {
		return value, false, nil
	}

	// Use the LookupProvider to get the LookupGroup
	lookupGroup := lookupProvider.Group(groupName)

	if lookupGroup == nil {
		return value, false, nil
	}

	// If the LookupGroup is writable, then try to add a new value
	if writableGroup, ok := lookupGroup.(WritableLookupGroup); ok {

		newValue, err := writableGroup.Add(newName)

		// Report the name that was rejected, not the empty value Add returned for it.
		if err != nil {
			return value, false, derp.Wrap(err, location, "Error adding new lookup value", groupName, element.Path, newName)
		}

		return newValue, true, nil
	}

	// Otherwise, the value cannot be written, so keep the original value
	return value, false, nil
}

// GetString returns the value of the element at the provided path.  If the schema is present,
// then it is used to resolve the value.  If the schema is not present, then the value is returned using path lookup instead.
func (element *Element) GetString(value any, s *schema.Schema) string {
	return FormatValue(element.getValue(value, s))
}

// GetSliceOfString rturns a slice of strings for a provided path.
func (element *Element) GetSliceOfString(value any, s *schema.Schema) []string {
	return formatValues(element.getValue(value, s))
}

// getValue returns the value of the element at the provided path.  If the schema is present,
// then it is used to resolve the value.  If the schema is not present, then the value is returned using path lookup instead.
func (element *Element) getValue(value any, s *schema.Schema) any {

	// RULE: A nil Element has no path to look up
	if element == nil {
		return nil
	}

	// If there is a schema, use it to get the value
	if s != nil {
		result, _ := s.Get(value, element.Path)
		return result
	}

	return nil
}

// AllElements returns pointers to all of the valid paths in this form
func (element *Element) AllElements() []*Element {

	var result []*Element

	// RULE: A nil Element has no paths
	if element == nil {
		return result
	}

	if element.ReadOnly {
		return result
	}

	// If THIS element has a Path, then add it to the result
	if element.Path == "" {
		result = []*Element{}
	} else {
		result = []*Element{element}
	}

	// Scan all child elements for THEIR paths, and add them to the result
	for index := range element.Children {
		result = append(result, element.Children[index].AllElements()...)
	}

	// Success
	return result
}

/***********************************
 * Serialization Methods
 ***********************************/

// UnmarshalMap parses data from a generic structure (mapof.Any) into a Form record.
func (element *Element) UnmarshalMap(data map[string]any) error {

	const location = "form.Element.UnmarshalMap"

	// RULE: A nil Element has nowhere to put the result
	if element == nil {
		return derp.Internal(location, "Element must not be nil")
	}

	element.ID = convert.String(data["id"])
	element.Type = convert.String(data["type"])
	element.Path = convert.String(data["path"])
	element.Label = convert.String(data["label"])
	element.Description = convert.String(data["description"])
	element.ReadOnly = convert.Bool(data["readOnly"])

	// Copy the options, compiling any that hold a template
	options, _ := data["options"].(map[string]any)
	element.Options = mapof.ParseTemplate(options)

	if children, ok := data["children"].([]any); ok {
		element.Children = make([]Element, len(children))
		for index, childInterface := range children {
			if childData, ok := childInterface.(map[string]any); ok {
				var child Element
				if err := child.UnmarshalMap(childData); err != nil {
					return derp.Wrap(err, location, "Error parsing child form information.", childInterface)
				}
				element.Children[index] = child
			} else {
				return derp.Internal(location, "Error parsing child form information.", childInterface)
			}
		}
	}

	return nil
}
