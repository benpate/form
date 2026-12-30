package widget

import (
	"strings"

	"github.com/benpate/derp"
	"github.com/benpate/form"
	"github.com/benpate/html"
	"github.com/benpate/rosetta/convert"
	"github.com/benpate/rosetta/schema"
)

// Text is a widget that creates a text input field.
type Text struct{}

// View generates the HTML for viewing a text input field.
func (widget Text) View(f *form.Form, e *form.Element, _ form.LookupProvider, value any, b *html.Builder) error {

	const location = "widget.Text.View"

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

// Edit generates the HTML for editing a text input field.
func (widget Text) Edit(f *form.Form, e *form.Element, provider form.LookupProvider, value any, b *html.Builder) error {

	const location = "widget.Text.Edit"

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

	scripts := make([]string, 0)

	validator, err := validatorScript(e, value)

	if err != nil {
		return derp.Wrap(err, location, "Rendering validator")
	}

	if validator != "" {
		b.Div().Class("badge-container").EndBracket()
		scripts = append(scripts, validator)
	}

	// Start building a new tag
	tag := b.Input("", e.Path).
		ID(e.ID).
		Aria("label", e.Label).
		Aria("description", e.Description).
		TabIndex("0")

	if focus, ok := e.Options.GetBoolOK("focus", value); ok && focus {
		tag.Attr("autofocus", "true")
	}

	if placeholder := e.Options.GetString("placeholder", value); placeholder != "" {
		tag.Attr("placeholder", placeholder)
	}

	// Enumeration Options
	lookupCodes, _ := form.GetLookupCodes(e, schemaElement, provider)
	if len(lookupCodes) > 0 {
		tag.Attr("list", "datalist-"+e.Path)
	}

	// Custom CSS style
	if style := e.Options.GetString("style", value); style != "" {
		tag.Attr("style", style)
	}

	// Add attributes that depend on what KIND of input we have.
	switch s := schemaElement.(type) {

	case schema.Integer:

		tag.Type("number")

		tag.Attr("step", convert.String(convert.IntDefault(e.Options.GetAny("step", value), 1)))

		if s.Minimum.IsPresent() {
			tag.Attr("min", s.Minimum.String())
		}

		if s.Maximum.IsPresent() {
			tag.Attr("max", s.Maximum.String())
		}

		if s.Required || e.Options.GetBool("required", value) {
			tag.Attr("required", "true")
		}

		if s.RequiredIf != "" {
			scripts = append(scripts, "install requiredIf(condition:'"+s.RequiredIf+"')")
		} else if requiredIf := e.Options.GetString("required-if", value); requiredIf != "" {
			scripts = append(scripts, "install requiredIf(condition:'"+requiredIf+"')")
		}

	case schema.Number:

		tag.Type("number")

		tag.Attr("step", form.FormatValue(convert.FloatDefault(e.Options.GetAny("step", value), 0.01)))

		if s.Minimum.IsPresent() {
			tag.Attr("min", s.Minimum.String())
		}

		if s.Maximum.IsPresent() {
			tag.Attr("max", s.Maximum.String())
		}

		if s.Required || e.Options.GetBool("required", value) {
			tag.Attr("required", "true")
		}

		if s.RequiredIf != "" {
			scripts = append(scripts, "install requiredIf(condition:'"+s.RequiredIf+"')")
		} else if requiredIf := e.Options.GetString("required-if", value); requiredIf != "" {
			scripts = append(scripts, "install requiredIf(condition:'"+requiredIf+"')")
		}

	case schema.String:

		switch s.Format {

		case "date":
			tag.Type("date")

		case "datetime":
			tag.Type("datetime-local")

		case "email":
			tag.Type("email")

		case "time":
			tag.Type("time")

		case "tel":
			tag.Type("tel")

		case "url":
			tag.Type("url")

		default:
			tag.Type("text")
		}

		if s.MinLength > 0 {
			tag.Attr("minlength", convert.String(s.MinLength))
		}

		if s.MaxLength > 0 {
			tag.Attr("maxlength", convert.String(s.MaxLength))
		}

		// A schema-defined pattern takes precedence; otherwise fall back to the option.
		if s.Pattern != "" {
			tag.Attr("pattern", s.Pattern)
		} else if pattern := e.Options.GetString("pattern", value); pattern != "" {
			tag.Attr("pattern", pattern)
		}

		if s.Required || e.Options.GetBool("required", value) {
			tag.Attr("required", "true")
		}

		if s.RequiredIf != "" {
			scripts = append(scripts, "install requiredIf(condition:'"+s.RequiredIf+"')")
		} else if requiredIf := e.Options.GetString("required-if", value); requiredIf != "" {
			scripts = append(scripts, "install requiredIf(condition:'"+requiredIf+"')")
		}

	default:
		tag.Type("text")
	}

	if autocomplete := e.Options.GetString("autocomplete", value); autocomplete != "" {
		tag.Attr("autocomplete", autocomplete)

		if autocomplete == "off" {
			tag.Attr("data-1p-ignore", "true")
		}
	}

	if autocorrect := e.Options.GetString("autocorrect", value); autocorrect != "" {
		tag.Attr("autocorrect", autocorrect)
	}

	if spellcheck := e.Options.GetString("spellcheck", value); spellcheck != "" {
		tag.Attr("spellcheck", spellcheck)
	}

	if len(scripts) > 0 {
		tag.Script(strings.Join(scripts, " "))
	}

	tag.Value(valueString)
	tag.Close()

	if len(lookupCodes) > 0 {
		b.Container("datalist").ID("datalist-" + e.Path)
		for _, lookupCode := range lookupCodes {
			b.Empty("option").Value(lookupCode.Value).Close() // Datalist options do not have an innerHTML
		}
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
// For Text widgets, labels are shown, so this always returns TRUE.
func (widget Text) ShowLabels() bool {
	return true
}

// ShowDescriptions is a part of the Widget interface.
// It returns the position of the description for this widget,
// which is either "TOP", "BOTTOM", or "NONE".
func (widget Text) ShowDescriptions() string {
	return "BOTTOM"
}

// Encoding is a part of the Widget interface.
// It returns the encoding type for this widget.
// For Text widgets, there is no special encoding,
// so this always returns an empty string.
func (widget Text) Encoding(_ *form.Element) string {
	return ""
}
