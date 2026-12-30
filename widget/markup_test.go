package widget

import (
	"strings"
	"testing"

	"github.com/benpate/derp"
	"github.com/benpate/form"
	"github.com/benpate/rosetta/mapof"
	"github.com/benpate/rosetta/schema"
	"github.com/benpate/rosetta/sliceof"
	"github.com/stretchr/testify/require"
)

// choiceProvider returns two LookupCodes: one with an icon and a description, and one with neither
type choiceProvider struct{}

// Group returns the two LookupCodes, regardless of the group name requested.
func (choiceProvider) Group(_ string) form.LookupGroup {
	return form.NewReadOnlyLookupGroup(
		form.LookupCode{Value: "a", Label: "A", Icon: "star", Description: "Pick A"},
		form.LookupCode{Value: "b", Label: "B"},
	)
}

// drawPlain renders one element over a small schema and returns its editor and viewer HTML
func drawPlain(t *testing.T, element form.Element, value mapof.Any, options ...string) (string, string) {
	t.Helper()

	UseAll()

	s := schema.New(schema.Object{Properties: schema.ElementMap{
		"x":        schema.String{},
		"required": schema.String{Required: true},
		"short":    schema.String{MaxLength: 5},
		"tags":     schema.Array{Items: schema.String{}},
		"location": placeObject(false, ""),
	}})

	f := form.New(s, element, options...)

	editor, err := f.Editor(value, choiceProvider{})
	require.NoError(t, err, "Editor for %q", element.Type)

	viewer, err := f.Viewer(value, choiceProvider{})
	require.NoError(t, err, "Viewer for %q", element.Type)

	return editor, viewer
}

// TestInputs_Focus confirms that "autofocus" is drawn only when the focus option is true
func TestInputs_Focus(t *testing.T) {

	paths := map[string]string{
		"date": "x", "datetime": "x", "time": "x", "password": "x", "place": "location",
		"select": "x", "select-group": "x", "text": "x", "textarea": "x",
	}

	for widgetType, path := range paths {

		draw := func(options mapof.Template) string {
			options["provider"] = "test"
			options["children"] = "short"
			editor, _ := drawPlain(t, form.Element{Type: widgetType, Path: path, Options: options}, mapof.Any{})
			return editor
		}

		require.Contains(t, draw(mapof.Template{"focus": true}), `autofocus="true"`, widgetType)
		require.NotContains(t, draw(mapof.Template{"focus": false}), "autofocus", widgetType)
		require.NotContains(t, draw(mapof.Template{}), "autofocus", widgetType)
	}
}

// TestInputs_Attributes confirms that each optional attribute is drawn when its option is set
func TestInputs_Attributes(t *testing.T) {

	check := func(widgetType string, path string, option string, value string, expected string) {
		t.Helper()

		with, _ := drawPlain(t, form.Element{Type: widgetType, Path: path, Options: mapof.Template{option: value}}, mapof.Any{})
		require.Contains(t, with, expected, "%s with %s", widgetType, option)

		without, _ := drawPlain(t, form.Element{Type: widgetType, Path: path}, mapof.Any{})
		require.NotContains(t, without, expected, "%s without %s", widgetType, option)
	}

	check("password", "x", "placeholder", "PH", `placeholder="PH"`)
	check("password", "x", "style", "color:red", `style="color:red"`)
	check("password", "x", "pattern", "[a-z]+", `pattern="[a-z]+"`)
	check("place", "location", "placeholder", "PH", `placeholder="PH"`)
	check("place", "location", "endpoint", "/places", `data-hx-get="/places"`)
	check("place", "location", "endpoint", "/places", `role="menu"`)
	check("text", "x", "style", "color:red", `style="color:red"`)
	check("text", "x", "autocomplete", "off", `autocomplete="off"`)
	check("text", "x", "autocomplete", "off", `data-1p-ignore="true"`)
	check("text", "x", "autocorrect", "on", `autocorrect="on"`)
	check("text", "x", "spellcheck", "true", `spellcheck="true"`)
	check("textarea", "x", "style", "color:red", `style="color:red"`)
	check("textarea", "x", "placeholder", "PH", `placeholder="PH"`)
	check("textarea", "short", "showLimit", "true", `script="install showLimit"`)
	check("time", "x", "default", "now", `make a Date set my valueAsDate to it`)

	// Only "off" hides a field from password managers
	email, _ := drawPlain(t, form.Element{Type: "text", Path: "x", Options: mapof.Template{"autocomplete": "email"}}, mapof.Any{})
	require.Contains(t, email, `autocomplete="email"`)
	require.NotContains(t, email, "data-1p-ignore")

	// Only "now" fills in the current time
	noon, _ := drawPlain(t, form.Element{Type: "time", Path: "x", Options: mapof.Template{"default": "12:00"}}, mapof.Any{})
	require.NotContains(t, noon, "valueAsDate")
}

// TestInputs_NoLimits confirms that a schema with no limits draws none
func TestInputs_NoLimits(t *testing.T) {

	textarea, _ := drawPlain(t, form.Element{Type: "textarea", Path: "x", Options: mapof.Template{"showLimit": true}}, mapof.Any{})
	require.NotContains(t, textarea, "maxlength")
	require.NotContains(t, textarea, "showLimit")

	// A list with no maximum always offers to add another row
	list, _ := drawPlain(t, form.Element{Type: "list", Path: "tags"}, mapof.Any{"tags": []string{"one", "two"}})
	require.NotContains(t, list, "data-minimum")
	require.NotContains(t, list, "data-maximum")
	require.NotContains(t, list, "maxlength")
	require.NotContains(t, list, `hidden="true"><i class="bi bi-plus-lg"`)
}

// TestButtons_Icon confirms that a button draws an icon only when it has one
func TestButtons_Icon(t *testing.T) {

	for _, widgetType := range []string{"check-button-group", "radio-button-group", "radio-button-group-horizontal"} {
		editor, _ := drawPlain(t, form.Element{Type: widgetType, Path: "x", Options: mapof.Template{"provider": "test"}}, mapof.Any{})
		require.Equal(t, 1, strings.Count(editor, "<i "), widgetType)
		require.Contains(t, editor, "bi bi-star", widgetType)
	}

	with, _ := drawPlain(t, form.Element{Type: "check-button", Path: "x", Options: mapof.Template{"value": "a", "icon": "star"}}, mapof.Any{})
	require.Contains(t, with, "bi bi-star")

	without, _ := drawPlain(t, form.Element{Type: "check-button", Path: "x", Options: mapof.Template{"value": "a"}}, mapof.Any{})
	require.NotContains(t, without, "<i ")
}

// TestCheckButton_Checked confirms that a button is checked only when its whole value is stored
func TestCheckButton_Checked(t *testing.T) {

	check := func(path string, stored any, expected bool) {
		t.Helper()
		element := form.Element{Type: "check-button", Path: path, Options: mapof.Template{"value": "a"}}
		editor, _ := drawPlain(t, element, mapof.Any{path: stored})
		require.Equal(t, expected, isChecked(editor, "a"), "%v", stored)
	}

	check("x", "a", true)
	check("x", "b", false)
	check("x", "cat", false)
	check("tags", []string{"b", "a"}, true)
	check("tags", sliceof.String{"b", "a"}, true)
	check("tags", []string{"cat"}, false)
}

// countReporter counts the errors sent to derp.Report
type countReporter struct{ count int }

// Report counts one error
func (reporter *countReporter) Report(error) { reporter.count++ }

// TestCheckButton_MissingValue confirms that a value that is not set yet draws unchecked, and reports no error
func TestCheckButton_MissingValue(t *testing.T) {

	reporter := &countReporter{}
	saved := derp.Reporters()
	derp.SetReporters(reporter)
	defer derp.SetReporters(saved...)

	for _, path := range []string{"x", "tags"} {
		editor, _ := drawPlain(t, form.Element{Type: "check-button", Path: path, Options: mapof.Template{"value": "a"}}, mapof.Any{})
		require.NotContains(t, editor, "checked", path)
	}

	require.Equal(t, 0, reporter.count)
}

// TestRadioButtons_NoCodes confirms that a radio button with no lookup codes offers one "true" value
func TestRadioButtons_NoCodes(t *testing.T) {

	for _, widgetType := range []string{"radio-button-group", "radio-button-group-horizontal"} {

		editor, viewer := drawPlain(t, form.Element{Type: widgetType, Path: "x", Label: "Only"}, mapof.Any{"x": "true"})
		require.Equal(t, 1, strings.Count(editor, "<input "), widgetType)
		require.Contains(t, editor, `value="true" aria-label="Only" tabIndex="0" checked="true"`, widgetType)
		require.Equal(t, `<div class="layout-value">Only</div>`, viewer, widgetType)
	}
}

// TestRadioButtons_Horizontal_Descriptions confirms that each description shows only beside its own value
func TestRadioButtons_Horizontal_Descriptions(t *testing.T) {

	editor, _ := drawPlain(t, form.Element{Type: "radio-button-group-horizontal", Path: "x", Options: mapof.Template{"provider": "test"}}, mapof.Any{})
	require.Equal(t, 1, strings.Count(editor, "install showIf"))
	require.Contains(t, editor, `data-script="install showIf(condition:&#39;x == a&#39;)">Pick A</div>`)
}

// TestRadioColors_CheckedAndID confirms that only the stored color is checked, and that the ID can be chosen
func TestRadioColors_CheckedAndID(t *testing.T) {

	element := form.Element{Type: "radio-colors", Path: "x", Options: mapof.Template{"provider": "test"}}
	editor, _ := drawPlain(t, element, mapof.Any{"x": "b"})
	require.Equal(t, 1, strings.Count(editor, "checked="))
	require.True(t, isChecked(editor, "b"))
	require.Contains(t, editor, `id="x.radio-colors.a"`)

	element.ID = "mine"
	editor, _ = drawPlain(t, element, mapof.Any{"x": "b"})
	require.Contains(t, editor, `id="mine.a"`)

	// Each label has its own ID
	require.Equal(t, 1, strings.Count(editor, `id="mine.a.label"`))
	require.Equal(t, 1, strings.Count(editor, `id="mine.b.label"`))
}

// TestSelectGroup_BlankOption confirms that a blank option is offered only when the value is optional
func TestSelectGroup_BlankOption(t *testing.T) {

	draw := func(path string) string {
		element := form.Element{Type: "select-group", Path: path, Options: mapof.Template{"provider": "test", "children": "short"}}
		editor, _ := drawPlain(t, element, mapof.Any{path: "a"})
		return editor
	}

	// Ungrouped codes draw one option for their empty group, and an optional value adds a blank one
	require.Equal(t, 2, strings.Count(draw("x"), "<option"))
	require.Equal(t, 1, strings.Count(draw("required"), "<option"))

	// A path that is missing from the schema draws without failing
	require.Equal(t, 1, strings.Count(draw("missing"), "<option"))
}

// TestSelectIcons_FirstCodeSelected confirms that the first code is a selection, and not "None"
func TestSelectIcons_FirstCodeSelected(t *testing.T) {

	result := editSelectIcons(t, false, "folder")

	require.True(t, isChecked(result, "folder"))
	require.False(t, isChecked(result, ""))
	require.Contains(t, result, `<span class="select-icons-button-label">Folder</span>`)
	require.Contains(t, result, `id="select-icons-color-0" value="" aria-label="None"`)
	require.Equal(t, 1, strings.Count(result, `id="select-icons-color-1"`))
}

// TestLabel_DrawsWhatIsSet confirms that a label draws its label and description, and nothing for a blank one
func TestLabel_DrawsWhatIsSet(t *testing.T) {

	check := func(element form.Element, expected string) {
		t.Helper()
		element.Type = "label"
		editor, viewer := drawPlain(t, element, nil)
		require.Equal(t, expected, editor)
		require.Equal(t, expected, viewer)
	}

	check(form.Element{}, "")
	check(form.Element{Label: "One"}, "<div>One</div>")
	check(form.Element{Description: "<b>Two</b>"}, "<div><b>Two</b></div>")
	check(form.Element{Label: "One", Description: "<b>Two</b>"}, "<div>One</div><div><b>Two</b></div>")
}

// TestContainer_Options confirms that the show-if-option and hide-if-option settings apply to the viewer
func TestContainer_Options(t *testing.T) {

	element := form.Element{Type: "container", Children: []form.Element{
		{Type: "text", Path: "x"},
		{Type: "text", Path: "short", Options: mapof.Template{"show-if-option": "extra"}},
		{Type: "text", Path: "required", Options: mapof.Template{"hide-if-option": "extra"}},
	}}
	value := mapof.Any{"x": "XX", "short": "SS", "required": "RR"}

	_, viewer := drawPlain(t, element, value)
	require.Contains(t, viewer, "XX")
	require.NotContains(t, viewer, "SS")
	require.Contains(t, viewer, "RR")

	_, viewer = drawPlain(t, element, value, "extra:true")
	require.Contains(t, viewer, "XX")
	require.Contains(t, viewer, "SS")
	require.NotContains(t, viewer, "RR")
}

// TestLayout_Exact confirms the markup of a layout: its titles, wrappers, and where each wrapper closes
func TestLayout_Exact(t *testing.T) {

	children := []form.Element{
		{Type: "text", Path: "x", Label: "X", Description: "Top"},
		{Type: "hidden", Path: "required"},
		{Type: "text", Path: "short", Label: "S", Options: mapof.Template{"show-if": "x is y"}},
	}

	body := `<div class="layout-elements">` +
		`<div class="layout-element layout-group-element"><label for="x_text" aria-hidden="true">X</label>` +
		`<div class="layout-value ">1</div><div aria-hidden="true" class="text-sm gray40">Top</div></div>` +
		`<div class="layout-element layout-group-element" data-script="install showIf(condition:&#39;x is y&#39;)"><label for="short_text" aria-hidden="true">S</label>` +
		`<div class="layout-value ">2</div></div></div></div>`

	value := mapof.Any{"x": "1", "short": "2"}

	// With neither a label nor a description, no title is drawn
	_, viewer := drawPlain(t, form.Element{Type: "layout-group", Children: children}, value)
	require.Equal(t, `<div class="layout layout-group">`+body, viewer)

	_, viewer = drawPlain(t, form.Element{Type: "layout-group", Label: "L", Description: "D", Children: children}, value)
	require.Equal(t, `<div class="layout layout-group"><div class="layout-title">L</div><div class="layout-description">D</div>`+body, viewer)
}

// TestLayout_TopDescription confirms that a "TOP" description is drawn once, above its widget
func TestLayout_TopDescription(t *testing.T) {

	element := form.Element{Type: "layout-group", Children: []form.Element{
		{Type: "radio-colors", Path: "x", Options: mapof.Template{"provider": "test"}, Description: "Help"},
	}}

	editor, _ := drawPlain(t, element, mapof.Any{})
	help := strings.Index(editor, `<div aria-hidden="true" class="text-sm gray40">Help</div>`)
	require.GreaterOrEqual(t, help, 0)
	require.Less(t, help, strings.Index(editor, "<input"))
}

// TestLayout_HiddenHasNoWrapper confirms that hidden and toggle-group children are not wrapped
func TestLayout_HiddenHasNoWrapper(t *testing.T) {

	element := form.Element{Type: "layout-group", Children: []form.Element{{Type: "hidden", Path: "x"}}}

	editor, _ := drawPlain(t, element, mapof.Any{})
	require.NotContains(t, editor, "layout-group-element")
}

// TestLayout_Encoding confirms that a layout takes the encoding of the first child that needs one
func TestLayout_Encoding(t *testing.T) {

	UseAll()

	for _, layout := range []string{"container", "layout-group", "layout-horizontal", "layout-tabs", "layout-vertical"} {

		plain := form.Element{Type: layout, Children: []form.Element{{Type: "text", Path: "x"}}}
		require.Equal(t, "", plain.Encoding(), layout)

		upload := form.Element{Type: layout, Children: []form.Element{
			{Type: "unrecognized"}, {Type: "text", Path: "x"}, {Type: "upload", Path: "x"},
		}}
		require.Equal(t, "multipart/form-data", upload.Encoding(), layout)
	}
}

// TestLayoutTabs_Exact confirms the labels, IDs, and visible panel of a set of tabs
func TestLayoutTabs_Exact(t *testing.T) {

	children := []form.Element{{Type: "hidden", Path: "x", Label: "First"}, {Type: "hidden", Path: "short"}}

	tab := func(id string, label string, selected string) string {
		return `<button type="button" role="tab" id="tab-` + id + `" class="tab-label" aria-controls="panel-` + id + `" tabIndex="0"` + selected + `>` + label + `</button>`
	}

	// With no options, tabs use their children's labels, then a number, and draw no title
	editor, _ := drawPlain(t, form.Element{Type: "layout-tabs", Children: children}, mapof.Any{})
	require.True(t, strings.HasPrefix(editor, `<div class="tabs" data-script="install TabContainer"><div role="tablist">`+
		tab("tabcontainer-0", "First", ` aria-selected="true"`)+tab("tabcontainer-1", "Tab 1", "")+`</div>`), editor)

	require.Contains(t, editor, `<div role="tabpanel" id="panel-tabcontainer-0" aria-labelledby="tab-tabcontainer-0">`)
	require.Contains(t, editor, `<div role="tabpanel" id="panel-tabcontainer-1" aria-labelledby="tab-tabcontainer-1" hidden="true">`)

	// The label, ID, labels option, and selected-tab option each replace a default
	element := form.Element{Type: "layout-tabs", ID: "mine", Label: "Title", Options: mapof.Template{"labels": "One"}, Children: children}
	editor, _ = drawPlain(t, element, mapof.Any{}, "selected-tab:1")
	require.True(t, strings.HasPrefix(editor, `<div class="layout-title">Title</div><div class="tabs" data-script="install TabContainer"><div role="tablist">`+
		tab("mine-0", "One", "")+tab("mine-1", "Tab 1", ` aria-selected="true"`)+`</div>`), editor)

	// The panel that shows is the one that belongs to the selected tab
	require.Contains(t, editor, `<div role="tabpanel" id="panel-mine-0" aria-labelledby="tab-mine-0" hidden="true">`)
	require.Contains(t, editor, `<div role="tabpanel" id="panel-mine-1" aria-labelledby="tab-mine-1">`)

	// A selected tab that does not exist selects the first one, so that one panel always shows
	for _, option := range []string{"selected-tab:2", "selected-tab:-1", "selected-tab:x"} {
		editor, _ = drawPlain(t, form.Element{Type: "layout-tabs", Children: children}, mapof.Any{}, option)
		require.Contains(t, editor, tab("tabcontainer-0", "First", ` aria-selected="true"`), option)
		require.Contains(t, editor, `<div role="tabpanel" id="panel-tabcontainer-0" aria-labelledby="tab-tabcontainer-0">`, option)
		require.Equal(t, 1, strings.Count(editor, `hidden="true"`), option)
	}

	// An empty labels option is the same as none
	editor, _ = drawPlain(t, form.Element{Type: "layout-tabs", Options: mapof.Template{"labels": ""}, Children: children}, mapof.Any{})
	require.Contains(t, editor, tab("tabcontainer-0", "First", ` aria-selected="true"`))
}

// TestUpload_Filename_RootPath confirms that a file at the root of a website loses its slash
func TestUpload_Filename_RootPath(t *testing.T) {
	s := uploadSchema()
	require.Equal(t, "photo.png", Upload{}.filename(&form.Element{Type: "upload", Path: "iconUrl"}, &s, mapof.Any{}, "/photo.png"))
}
