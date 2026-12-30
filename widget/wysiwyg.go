package widget

import (
	"github.com/benpate/derp"
	"github.com/benpate/form"
	"github.com/benpate/html"
)

// WYSIWYG is a widget that creates a rich-text editor backed by a hidden input.
type WYSIWYG struct{}

// View generates the read-only HTML for this rich-text value, emitting it as raw HTML.
func (widget WYSIWYG) View(f *form.Form, e *form.Element, _ form.LookupProvider, value any, b *html.Builder) error {

	const location = "widget.WYSIWYG.View"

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

	// RULE: WriteString panics without a Builder. Everywhere else, a nil Builder draws nothing.
	if b == nil {
		return nil
	}

	// RULE: WriteString also panics until the Builder has a buffer, and Grow makes one only for a real size
	if valueString == "" {
		return nil
	}

	b.Grow(len(valueString))

	// The stored value IS markup, so it is written verbatim. Sanitize it before it reaches this widget.
	// WriteString never fails, so the returned error is discarded.
	// TODO: LOW: apply schema formats?
	_, _ = b.WriteString(valueString)

	// What you see is what you get
	return nil
}

// Edit generates the editable HTML for this rich-text editor.
func (widget WYSIWYG) Edit(f *form.Form, e *form.Element, _ form.LookupProvider, value any, b *html.Builder) error {

	const location = "widget.WYSIWYG.Edit"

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

	// Start building a new tag
	b.Input("hidden", e.Path).
		Value(valueString).
		Close()

	b.Div().ID("content-editor")
	b.Div().Class("wysiwyg").Script("install wysiwyg(name:'" + e.Path + "') install hotkey")
	b.Div().Class("wysiwyg-toolbar").Attr("hidden", "true")
	{
		b.Span().Class("wysiwyg-toolbar-group").EndBracket()
		b.Button().Data("command", "formatBlock").Data("command-value", "h1").InnerText("H1").Close()
		b.Button().Data("command", "formatBlock").Data("command-value", "h2").InnerText("H2").Close()
		b.Button().Data("command", "formatBlock").Data("command-value", "h3").InnerText("H3").Close()
		b.Button().Data("command", "formatBlock").Data("command-value", "p").InnerText("P").Close()
		b.Close()
	}
	{
		b.Span().Class("wysiwyg-toolbar-group").EndBracket()
		b.Button().Data("command", "bold").Aria("keyshortcuts", "Ctrl+B").InnerText("B").Close()
		b.Button().Data("command", "italic").Aria("keyshortcuts", "Ctrl+I").InnerText("I").Close()
		b.Button().Data("command", "underline").Aria("keyshortcuts", "Ctrl+U").InnerText("U").Close()
		b.Close()
	}
	{
		b.Span().Class("wysiwyg-toolbar-group").EndBracket()
		b.Button().Data("command", "createLink").Aria("keyshortcuts", "Ctrl+K")
		b.Container("i").Class("ti", "ti-link").Close()
		b.Close()
		b.Button().Data("command", "unlink").Aria("keyshortcuts", "Ctrl+Shift+K")
		b.Container("i").Class("ti", "ti-unlink").Close()
		b.Close()
		b.Close()
	}
	{
		b.Span().Class("wysiwyg-toolbar-group").Attr("hidden", "true").EndBracket()
		b.Button().Data("command", "cut").Aria("keyshortcuts", "Ctrl+X").InnerText("Cut").Close()
		b.Button().Data("command", "copy").Aria("keyshortcuts", "Ctrl+C").InnerText("Copy").Close()
		b.Button().Data("command", "paste").Aria("keyshortcuts", "Ctrl+V").InnerText("Paste").Close()
		b.Button().Data("command", "undo").Aria("keyshortcuts", "Ctrl+Z").InnerText("Undo").Close()
		b.Button().Data("command", "redo").Aria("keyshortcuts", "Ctrl+Shift+Z").InnerText("Redo").Close()
		b.Close()
	}
	b.Close()

	b.Div().Class("wysiwyg-editor").InnerText(valueString)
	b.CloseAll()

	return nil
}

/***********************************
 * Widget Metadata
 ***********************************/

// ShowLabels is a part of the Widget interface.
// It returns TRUE if this widget requires labels to be displayed around it.
// For WYSIWYG widgets, labels are shown, so this always returns TRUE.
func (widget WYSIWYG) ShowLabels() bool {
	return true
}

// ShowDescriptions is a part of the Widget interface.
// It returns the position of the description for this widget,
// which is either "TOP", "BOTTOM", or "NONE".
func (widget WYSIWYG) ShowDescriptions() string {
	return "BOTTOM"
}

// Encoding is a part of the Widget interface.
// It returns the encoding type for this widget.
// For WYSIWYG widgets, there is no special encoding,
// so this always returns an empty string.
func (widget WYSIWYG) Encoding(_ *form.Element) string {
	return ""
}
