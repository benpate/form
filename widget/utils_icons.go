package widget

import (
	"regexp"

	"github.com/benpate/form"
	"github.com/benpate/html"
)

// loadingIcon draws an inline SVG spinner, animated by the host theme's .spinner class.
func loadingIcon(b *html.Builder) {
	b.Container("svg").
		Class("spinner").
		Style("height:1.5em", "width:1.5em").
		Attr("xmlns", "http://www.w3.org/2000/svg").
		Attr("viewBox", "0 0 24 24").
		Attr("fill", "none").
		Attr("stroke", "currentColor").
		Attr("stroke-width", "2.25").
		Attr("stroke-linecap", "round").
		Attr("aria-hidden", "true").
		InnerHTML(loadingIconLines)
}

// loadingIconLines holds the spinner's eight lines, clockwise from the solid one at the top.
const loadingIconLines = `<path d="M12 2.5v4"/>` +
	`<path d="M12 2.5v4" opacity="0.15" transform="rotate(45 12 12)"/>` +
	`<path d="M12 2.5v4" opacity="0.27" transform="rotate(90 12 12)"/>` +
	`<path d="M12 2.5v4" opacity="0.38" transform="rotate(135 12 12)"/>` +
	`<path d="M12 2.5v4" opacity="0.5" transform="rotate(180 12 12)"/>` +
	`<path d="M12 2.5v4" opacity="0.62" transform="rotate(225 12 12)"/>` +
	`<path d="M12 2.5v4" opacity="0.73" transform="rotate(270 12 12)"/>` +
	`<path d="M12 2.5v4" opacity="0.85" transform="rotate(315 12 12)"/>`

// locateIcon draws an inline SVG crosshair, used by the Place widget.
func locateIcon(b *html.Builder) {
	b.Container("svg").
		Style("height:1.5em", "width:1.5em").
		Attr("xmlns", "http://www.w3.org/2000/svg").
		Attr("fill", "currentColor").
		Attr("viewBox", "0 0 16 16")

	b.Container("path").
		Attr("d", "M8.5.5a.5.5 0 0 0-1 0v.518A7 7 0 0 0 1.018 7.5H.5a.5.5 0 0 0 0 1h.518A7 7 0 0 0 7.5 14.982v.518a.5.5 0 0 0 1 0v-.518A7 7 0 0 0 14.982 8.5h.518a.5.5 0 0 0 0-1h-.518A7 7 0 0 0 8.5 1.018zm-6.48 7A6 6 0 0 1 7.5 2.02v.48a.5.5 0 0 0 1 0v-.48a6 6 0 0 1 5.48 5.48h-.48a.5.5 0 0 0 0 1h.48a6 6 0 0 1-5.48 5.48v-.48a.5.5 0 0 0-1 0v.48A6 6 0 0 1 2.02 8.5h.48a.5.5 0 0 0 0-1zM8 10a2 2 0 1 0 0-4 2 2 0 0 0 0 4").
		Close()

	b.Close()
}

// iconNameFormat matches the icon names that are safe to write into a CSS class.
var iconNameFormat = regexp.MustCompile(`^[a-z0-9-]+$`)

// iconName returns the icon name for a LookupCode, preferring the explicit Icon
// field and falling back to the Value. It returns "" for an unusable name.
func iconName(lookupCode form.LookupCode) string {

	result := lookupCode.Icon

	if result == "" {
		result = lookupCode.Value
	}

	// RULE: Attribute values are escaped, so a rejected name is class injection
	// rather than markup injection -- but a space still adds an arbitrary class.
	if !iconNameFormat.MatchString(result) {
		return ""
	}

	return result
}
