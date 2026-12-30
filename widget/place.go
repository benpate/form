package widget

import (
	"net/url"
	"strings"

	"github.com/benpate/derp"
	"github.com/benpate/form"
	"github.com/benpate/html"
	"github.com/benpate/rosetta/schema"
)

// Place is a form widget that presents an address lookup box. It returns
// a place name, latitude, and longitude.  If an endpoint URL is provided,
// then this widget will query the server for matching place names.
type Place struct{}

// View is a part of the Widget interface.
// It builds the HTML for viewing this element.
func (widget Place) View(f *form.Form, e *form.Element, _ form.LookupProvider, value any, b *html.Builder) error {

	const location = "widget.Place.View"

	// RULE: This widget cannot draw without a Form
	if f == nil {
		return derp.Internal(location, "Form must not be nil")
	}

	// RULE: This widget cannot draw without an Element
	if e == nil {
		return derp.Internal(location, "Element must not be nil")
	}

	// find the path and schema to use
	valueString := widget.getString(e, &f.Schema, "name", value)

	// TODO: LOW: Apply formatting options?
	b.Div().Class("layout-value", e.Options.GetString("class", value)).InnerText(valueString).Close()
	return nil
}

// Edit is a part of the Widget interface.
// It builds the HTML for editing this element.
func (widget Place) Edit(f *form.Form, e *form.Element, _ form.LookupProvider, value any, b *html.Builder) error {

	const location = "widget.Place.Edit"

	// RULE: This widget cannot draw without a Form
	if f == nil {
		return derp.Internal(location, "Form must not be nil")
	}

	// RULE: This widget cannot draw without an Element
	if e == nil {
		return derp.Internal(location, "Element must not be nil")
	}

	e.ID = strings.ReplaceAll(e.ID, ".", "_")

	searchID := e.ID + "_search"
	formattedID := e.ID + "_formatted"
	latitudeID := e.ID + "_latitude"
	longitudeID := e.ID + "_longitude"
	menuID := e.ID + "_menu"

	scripts := make([]string, 0)

	// Widget Wrapper + Positioning
	b.Div().
		ID(e.ID).
		Script("install PlaceSelect", "install Menu(input:#"+formattedID+")").
		Data("hx-indicator", "#"+e.ID)

	b.Div().Style("position:relative")

	// Complications
	b.Div().
		Style("position:absolute", "right:2px", "top:2px", "bottom:2px", "padding:var(--rhythm)", "background-color:var(--input-background)").
		EndBracket()

	{
		// Loading Icon
		b.Span().
			Class("PlaceSelectLoading htmx-request-show").
			Style("color:var(--gray50)")

		loadingIcon(b)
		b.Close()

		// PlaceSelect Icon
		b.Span().
			Class("PlaceSelectIcon").
			Style("display:none", "cursor:pointer", "color:var(--gray50)")

		locateIcon(b)
		b.Close()
	}

	b.Close()

	// Latitude (hidden)
	b.Input("hidden", e.Path+".latitude").
		ID(latitudeID).
		Class("PlaceSelectLatitude").
		Value(widget.getString(e, &f.Schema, "latitude", value)).
		Close()

	// Longitude (hidden)
	b.Input("hidden", e.Path+".longitude").
		ID(longitudeID).
		Class("PlaceSelectLongitude").
		Value(widget.getString(e, &f.Schema, "longitude", value)).
		Close()

	// Formatted (hidden)
	b.Input("hidden", e.Path+".formatted").
		ID(formattedID).
		Class("PlaceSelectFormatted").
		Value(widget.getString(e, &f.Schema, "formatted", value)).
		Close()

	// Search Box
	tag := b.Input("text", "q").
		ID(searchID).
		Class("PlaceSelectSearch").
		Value(widget.getString(e, &f.Schema, "formatted", value)).
		Aria("label", e.Label).
		Aria("description", e.Description).
		TabIndex("0").
		Attr("autocomplete", "off").
		Attr("data-1p-ignore", "true")

	if focus, ok := e.Options.GetBoolOK("focus", value); ok && focus {
		tag.Attr("autofocus", "true")
	}

	if placeholder := e.Options.GetString("placeholder", value); placeholder != "" {
		tag.Attr("placeholder", placeholder)
	}

	// Require a place when the schema or the element's options say so
	required, requiredIf := placeRequirement(e.GetSchema(&f.Schema))

	if required || e.Options.GetBool("required", value) {
		tag.Attr("required", "true")
	}

	if requiredIf == "" {
		requiredIf = e.Options.GetString("required-if", value)
	}

	if requiredIf != "" {
		scripts = append(scripts, "install requiredIf(condition:'"+requiredIf+"')")
	}

	endpoint := e.Options.GetString("endpoint", value)

	if endpoint != "" {
		tag.Attr("list", menuID)
		tag.Data("hx-get", endpoint)
		tag.Data("hx-vals", `js:{longitude:localStorage.getItem('longitude'), latitude:localStorage.getItem('latitude')}`)
		tag.Data("hx-trigger", "keyup changed throttle:200ms")
		tag.Data("hx-target", "#"+menuID)
		tag.Data("hx-swap", "innerHTML")
		tag.Data("hx-push-url", "false")
	}

	if len(scripts) > 0 {
		tag.Script(strings.Join(scripts, " "))
	}

	b.Close()
	b.Close()

	if endpoint != "" {
		b.Div().
			ID(menuID).
			Role("menu").
			Style("display:none").
			Close()
	}

	b.CloseAll()
	return nil
}

/***********************************
 * Custom Setter
 ***********************************/

// SetURLValue is a part of the URLValueSetter interface.
// It applies applies all values from a url.Values slice to the provided object.
func (widget Place) SetURLValue(form *form.Form, element *form.Element, object any, values url.Values) error {

	const location = "form.widget.Place.SetURLValue"

	// RULE: This widget cannot save without a Form
	if form == nil {
		return derp.Internal(location, "Form must not be nil")
	}

	// RULE: This widget cannot save without an Element
	if element == nil {
		return derp.Internal(location, "Element must not be nil")
	}

	// Set Full Name
	formattedPath := element.Path + ".formatted"
	formatted := values.Get(formattedPath)

	if err := form.Schema.Set(object, formattedPath, formatted); err != nil {
		return derp.Wrap(err, location, "Unable to set formatted", formattedPath)
	}

	// Set Longitude
	longitudePath := element.Path + ".longitude"
	longitude := placeCoordinate(values.Get(longitudePath))

	if err := form.Schema.Set(object, longitudePath, longitude); err != nil {
		return derp.Wrap(err, location, "Unable to set longitude", longitudePath)
	}

	// Set Latitude
	latitudePath := element.Path + ".latitude"
	latitude := placeCoordinate(values.Get(latitudePath))

	if err := form.Schema.Set(object, latitudePath, latitude); err != nil {
		return derp.Wrap(err, location, "Unable to set latitude", latitudePath)
	}

	// Success!
	return nil
}

/***********************************
 * Widget Metadata
 ***********************************/

// ShowLabels is a part of the Widget interface.
// It returns TRUE if this widget requires labels to be displayed around it.
// For Place widgets, labels are shown, so this always returns TRUE.
func (widget Place) ShowLabels() bool {
	return true
}

// ShowDescriptions is a part of the Widget interface.
// It returns the position of the description for this widget,
// which is either "TOP", "BOTTOM", or "NONE".
func (widget Place) ShowDescriptions() string {
	return "BOTTOM"
}

// Encoding is a part of the Widget interface.
// It returns the encoding type for this widget.
// For Place widgets, there is no special encoding,
// so this always returns an empty string.
func (widget Place) Encoding(_ *form.Element) string {
	return ""
}

/***********************************
 * Helper Methods
 ***********************************/

// placeRequirement returns the "required" and "required-if" rules of a Place's schema,
// which is an Object (name, address, and coordinates) or a String
func placeRequirement(element schema.Element) (bool, string) {

	switch s := element.(type) {

	case schema.Object:
		return s.Required, s.RequiredIf

	case schema.String:
		return s.Required, s.RequiredIf
	}

	// Any other schema carries no rule of its own
	return false, ""
}

// getString returns one sub-property of this element's value ("name", "latitude",
// or "longitude") as a string, or an empty string when the path cannot be read.
func (widget Place) getString(element *form.Element, schema *schema.Schema, subPath string, value any) string {

	path := element.Path + "." + subPath

	if result, err := schema.Get(value, path); err == nil {
		return form.FormatValue(result)
	}

	return ""
}

// placeCoordinate returns a posted coordinate, or "0" when it is blank.  The search box blanks
// both coordinates while a visitor types, and an empty Place renders its coordinates as "0".
func placeCoordinate(value string) string {

	if value == "" {
		return "0"
	}

	return value
}
