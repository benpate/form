package widget

import (
	"github.com/benpate/derp"
	"github.com/benpate/form"
	"github.com/benpate/html"
	"github.com/benpate/rosetta/convert"
	"github.com/benpate/rosetta/schema"
)

// TextArea renders a long text <textarea> widget
type TextArea struct{}

// View generates the read-only HTML for this text-area value.
func (widget TextArea) View(f *form.Form, e *form.Element, _ form.LookupProvider, value any, b *html.Builder) error {

	const location = "widget.TextArea.View"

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

	// TODO: LOW: apply schema formats?
	b.Div().Class("layout-value").InnerText(valueString).Close()
	return nil
}

// Edit generates the editable HTML for this text-area input field.
func (widget TextArea) Edit(f *form.Form, e *form.Element, _ form.LookupProvider, value any, b *html.Builder) error {

	const location = "widget.TextArea.Edit"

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

	if e.ID == "" {
		e.ID = e.Path + "." + e.Type
	}

	// Start building a new tag
	tag := b.Container("textarea").
		Name(e.Path).
		ID(e.ID).
		Attr("hint", e.Description)

	// RULE: Only a positive "rows" option is written. GetInt returns zero for a
	// missing option, and rows="0" is not a valid size.
	if rows := e.Options.GetInt("rows", value); rows > 0 {
		tag.Attr("rows", convert.String(rows))
	}

	tag.Aria("labelledby", e.ID+".label").
		Aria("describedby", e.ID+".description").
		TabIndex("0")

	// Autofocus
	if focus, ok := e.Options.GetBoolOK("focus", value); ok && focus {
		tag.Attr("autofocus", "true")
	}

	// Custom CSS style
	if style := e.Options.GetString("style", value); style != "" {
		tag.Attr("style", style)
	}

	// Add placeholder
	if placeholder := e.Options.GetString("placeholder", value); placeholder != "" {
		tag.Attr("placeholder", placeholder)
	}

	// A schema-defined pattern takes precedence; otherwise fall back to the option.
	if schemaString, ok := schemaElement.(schema.String); ok && schemaString.Pattern != "" {
		tag.Attr("pattern", schemaString.Pattern)
	} else if pattern := e.Options.GetString("pattern", value); pattern != "" {
		tag.Attr("pattern", pattern)
	}

	// Add attributes that depend on what KIND of input we have.
	if schemaString, ok := schemaElement.(schema.String); ok {

		if schemaString.MinLength > 0 {
			tag.Attr("minlength", convert.String(schemaString.MinLength))
		}

		if schemaString.MaxLength > 0 {
			tag.Attr("maxlength", convert.String(schemaString.MaxLength))
		}

		if schemaString.Required {
			tag.Attr("required", "true")
		}

		if schemaString.MaxLength > 0 {
			if e.Options.GetBool("showLimit", value) {
				tag.Attr("script", "install showLimit")
			}
		}
	}

	tag.InnerText(valueString).Close()
	return nil
}

/***********************************
 * Widget Metadata
 ***********************************/

// ShowLabels is a part of the Widget interface.
// It returns TRUE if this widget requires labels to be displayed around it.
// For TextArea widgets, labels are shown, so this always returns TRUE.
func (widget TextArea) ShowLabels() bool {
	return true
}

// ShowDescriptions is a part of the Widget interface.
// It returns the position of the description for this widget,
// which is either "TOP", "BOTTOM", or "NONE".
func (widget TextArea) ShowDescriptions() string {
	return "BOTTOM"
}

// Encoding is a part of the Widget interface.
// It returns the encoding type for this widget.
// For TextArea widgets, there is no special encoding,
// so this always returns an empty string.
func (widget TextArea) Encoding(_ *form.Element) string {
	return ""
}
