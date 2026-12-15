package widget

import (
	"strings"

	"github.com/benpate/form"
	"github.com/benpate/html"
	"github.com/benpate/rosetta/schema"
	"github.com/benpate/rosetta/slice"
)

// iif returns trueValue when the condition is met, and falseValue when it is not.
func iif[T any](condition bool, trueValue T, falseValue T) T {
	if condition {
		return trueValue
	}
	return falseValue
}

// isRequired returns TRUE if either the schema or the form element marks this
// field as required, rendering a "required" template against the value.
func isRequired(element *form.Element, schemaElement schema.Element, value any) bool {

	if schemaElement != nil {
		if schemaElement.IsRequired() {
			return true
		}
	}

	if element != nil {
		if element.Options.GetBool("required", value) {
			return true
		}
	}

	return false
}

// valueOrDefault returns the element's value as a string, or the schema's declared
// default when the object has no value for this path.
func valueOrDefault(f *form.Form, e *form.Element, value any) string {

	if isAbsent(f, e, value) {
		return declaredDefault(e.GetSchema(&f.Schema))
	}

	return e.GetString(value, &f.Schema)
}

// valuesOrDefault returns the element's values, or the schema's declared default
// when the object has no value for this path.
func valuesOrDefault(f *form.Form, e *form.Element, value any) []string {

	if !isAbsent(f, e, value) {
		return e.GetSliceOfString(value, &f.Schema)
	}

	// RULE: A select posts the option it shows, so a missing value shows the schema's
	// default, or the first save writes whichever option happens to be first.
	if fallback := declaredDefault(e.GetSchema(&f.Schema)); fallback != "" {
		return []string{fallback}
	}

	return nil
}

// isAbsent returns TRUE when the object holds no value at all for this element's path.
func isAbsent(f *form.Form, e *form.Element, value any) bool {

	// RULE: A stored empty string is a choice, and only a missing value takes the default.
	// rosetta reports a missing value as nil with an error, so the error adds nothing here.
	result, _ := f.Schema.Get(value, e.Path)
	return result == nil
}

// declaredDefault returns the default that a schema element declares, formatted for HTML,
// or an empty string when it declares none.
func declaredDefault(schemaElement schema.Element) string {

	// RULE: Only a declared default counts. DefaultValue reports 0 or false for a number
	// or boolean with none, which would select an option that nobody chose.
	switch typed := schemaElement.(type) {

	case schema.String:
		return typed.Default

	case schema.Integer:
		if typed.Default.IsPresent() {
			return form.FormatValue(typed.DefaultValue())
		}

	case schema.Number:
		if typed.Default.IsPresent() {
			return form.FormatValue(typed.DefaultValue())
		}

	case schema.Boolean:
		if typed.Default.IsPresent() {
			return form.FormatValue(typed.DefaultValue())
		}
	}

	return ""
}

// requiredIfCondition returns the "required-if" condition for this field, from its
// String schema when it has one, and from the form element's options otherwise.
func requiredIfCondition(element *form.Element, schemaElement schema.Element, value any) string {

	if stringElement, isString := schemaElement.(schema.String); isString {
		if stringElement.RequiredIf != "" {
			return stringElement.RequiredIf
		}
	}

	if element == nil {
		return ""
	}

	return element.Options.GetString("required-if", value)
}

// getElementID returns a DOM-safe ID for this element, generating one from its
// type and path when the element does not name one.
func getElementID(element *form.Element) string {

	result := element.ID
	if result == "" {
		result = element.Type + "-" + element.Path
	}

	return strings.ReplaceAll(result, ".", "-")
}

// selectedCode returns the first LookupCode whose Value matches the one provided,
// or an empty LookupCode when nothing matches.
func selectedCode(lookupCodes []form.LookupCode, value string) form.LookupCode {

	for _, lookupCode := range lookupCodes {
		if lookupCode.Value == value {
			return lookupCode
		}
	}

	return form.LookupCode{}
}

// selectedLabels returns the Label of every LookupCode whose Value appears in the
// provided list, in the order the LookupCodes were defined.
func selectedLabels(lookupCodes []form.LookupCode, values []string) []string {

	result := make([]string, 0, len(lookupCodes))

	for _, lookupCode := range lookupCodes {
		if slice.Contains(values, lookupCode.Value) {
			result = append(result, lookupCode.Label)
		}
	}

	return result
}

// drawValue writes text into the standard read-only "layout-value" wrapper.
// InnerText escapes the text, which matters because LookupCode labels reach this
// package from a LookupProvider and may hold whatever an end-user typed.
func drawValue(b *html.Builder, text string) {
	b.Div().Class("layout-value").InnerText(text).Close()
}
