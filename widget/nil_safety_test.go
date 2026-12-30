package widget

import (
	"net/url"
	"testing"

	"github.com/benpate/form"
	"github.com/benpate/html"
	"github.com/benpate/rosetta/mapof"
	"github.com/stretchr/testify/require"
)

// allWidgets returns one of every built-in widget, keyed by its registered type
func allWidgets() map[string]form.Widget {
	return map[string]form.Widget{
		"checkbox":                      Checkbox{},
		"check-button":                  CheckButton{},
		"check-button-group":            CheckButtonGroup{},
		"colorpicker":                   Colorpicker{},
		"container":                     Container{},
		"date":                          DatePicker{},
		"datetime":                      DateTimePicker{},
		"heading":                       Heading{},
		"hidden":                        Hidden{},
		"html":                          HTML{},
		"html-remote":                   HTMLRemote{},
		"label":                         Label{},
		"layout-group":                  LayoutGroup{},
		"layout-horizontal":             LayoutHorizontal{},
		"layout-tabs":                   LayoutTabs{},
		"layout-vertical":               LayoutVertical{},
		"list":                          List{},
		"multiselect":                   Multiselect{},
		"password":                      Password{},
		"place":                         Place{},
		"radio":                         Radio{},
		"radio-button-group":            RadioButtonGroup{},
		"radio-button-group-horizontal": RadioButtonGroupHorizontal{},
		"radio-colors":                  RadioColors{},
		"select":                        Select{},
		"select-group":                  SelectGroup{},
		"select-icons":                  SelectIcons{},
		"text":                          Text{},
		"textarea":                      TextArea{},
		"time":                          TimePicker{},
		"toggle":                        Toggle{},
		"upload":                        Upload{},
		"wysiwyg":                       WYSIWYG{},
	}
}

// TestWidgets_NilElement confirms that no widget panics without an Element, and that all but the
// widgets that draw nothing report it
func TestWidgets_NilElement(t *testing.T) {

	f := form.New(getTestSchema(), form.Element{})
	provider := testLookupProvider{}

	// These views ignore every argument and draw nothing
	emptyViews := map[string]bool{"check-button": true, "hidden": true, "layout-tabs": true}

	for name, widget := range allWidgets() {
		t.Run(name, func(t *testing.T) {
			require.Error(t, widget.Edit(&f, nil, provider, mapof.Any{}, html.New()))

			err := widget.View(&f, nil, provider, mapof.Any{}, html.New())
			require.Equal(t, emptyViews[name], err == nil, "View returned %v", err)

			require.NotPanics(t, func() { widget.Encoding(nil) })
		})
	}
}

// TestWidgets_NilForm confirms that a widget without a Form reports it, unless it never reads the Form
func TestWidgets_NilForm(t *testing.T) {

	provider := testLookupProvider{}

	// These methods draw from the Element alone, so they work without a Form
	editsWithoutForm := map[string]bool{"heading": true, "html": true, "html-remote": true, "label": true, "password": true}
	viewsWithoutForm := map[string]bool{"check-button": true, "heading": true, "hidden": true, "html": true, "html-remote": true, "label": true, "layout-tabs": true, "password": true}

	for name, widget := range allWidgets() {
		t.Run(name, func(t *testing.T) {
			element := form.Element{Type: name, Path: "name"}

			err := widget.Edit(nil, &element, provider, mapof.Any{}, html.New())
			require.Equal(t, editsWithoutForm[name], err == nil, "Edit returned %v", err)

			err = widget.View(nil, &element, provider, mapof.Any{}, html.New())
			require.Equal(t, viewsWithoutForm[name], err == nil, "View returned %v", err)
		})
	}
}

// TestWidgets_NilBuilder confirms that no widget panics when it has nowhere to draw
func TestWidgets_NilBuilder(t *testing.T) {

	f := form.New(getTestSchema(), form.Element{})
	provider := testLookupProvider{}
	value := mapof.Any{"name": "John"}

	for name, widget := range allWidgets() {
		t.Run(name, func(t *testing.T) {
			element := form.Element{Type: name, Path: "name"}

			require.NotPanics(t, func() { _ = widget.Edit(&f, &element, provider, value, nil) })
			require.NotPanics(t, func() { _ = widget.View(&f, &element, provider, value, nil) })
			require.NotPanics(t, func() { _ = widget.Edit(&f, &element, provider, value, &html.Builder{}) })
			require.NotPanics(t, func() { _ = widget.View(&f, &element, provider, value, &html.Builder{}) })
		})
	}
}

// TestWYSIWYG_View_ZeroBuilder confirms that the raw markup reaches a Builder that has no buffer yet
func TestWYSIWYG_View_ZeroBuilder(t *testing.T) {

	f := form.New(getTestSchema(), form.Element{})
	element := form.Element{Type: "wysiwyg", Path: "name"}
	b := html.Builder{}

	require.NoError(t, WYSIWYG{}.View(&f, &element, nil, mapof.Any{"name": "<b>John</b>"}, &b))
	require.Equal(t, "<b>John</b>", b.String())
}

// TestWidgets_SetURLValue_Nil confirms that the widgets with a setter of their own report a missing Form or Element
func TestWidgets_SetURLValue_Nil(t *testing.T) {

	f := form.New(getTestSchema(), form.Element{})

	for name, widget := range allWidgets() {

		setter, isSetter := widget.(form.URLValueSetter)

		if !isSetter {
			continue
		}

		t.Run(name, func(t *testing.T) {
			require.Error(t, setter.SetURLValue(nil, &form.Element{Path: "name"}, mapof.Any{}, url.Values{}))
			require.Error(t, setter.SetURLValue(&f, nil, mapof.Any{}, url.Values{}))
			require.NotPanics(t, func() { _ = setter.SetURLValue(&f, &form.Element{Path: "name"}, nil, nil) })
		})
	}
}
