package form

import (
	"strings"

	"github.com/benpate/rosetta/convert"
	"github.com/benpate/rosetta/mapof"
	"github.com/benpate/rosetta/schema"
	"github.com/benpate/rosetta/slice"
	"github.com/benpate/rosetta/sliceof"
)

// LookupCode represents a single value/label pair
// to be used in place of Enums for optional lists.
type LookupCode struct {
	Value       string `json:"value,omitempty"       form:"value"       bson:"value,omitempty"`       // Internal value of the LookupCode
	Label       string `json:"label,omitempty"       form:"label"       bson:"label,omitempty"`       // Human-friendly label/name of the LookupCode
	Description string `json:"description,omitempty" form:"description" bson:"description,omitempty"` // Optional long description of the LookupCode
	Icon        string `json:"icon,omitempty"        form:"icon"        bson:"icon,omitempty"`        // Optional icon to use when displaying the LookupCode
	Group       string `json:"group,omitempty"       form:"group"       bson:"group,omitempty"`       // Optional grouping to use when displaying the LookupCode
	Href        string `json:"href,omitempty"        form:"href"        bson:"href,omitempty"`        // Optional URL to use when using this LookupCode
}

// ParseLookupCode converts a LookupCode, a map, a string, or a number into a LookupCode, using a
// string or number as both its Value and Label. Anything else returns an empty LookupCode.
func ParseLookupCode(value any) LookupCode {

	switch typed := value.(type) {

	case LookupCode:
		return typed

	case string:

		return LookupCode{
			Value: typed,
			Label: typed,
		}

	case float64, float32, int, int64:
		return NewLookupCode(FormatValue(typed))

	case mapof.Any:

		return LookupCode{
			Value:       FormatValue(typed["value"]),
			Label:       typed.GetString("label"),
			Description: typed.GetString("description"),
			Icon:        typed.GetString("icon"),
			Group:       typed.GetString("group"),
			Href:        typed.GetString("href"),
		}

	case mapof.String:

		return LookupCode{
			Value:       typed.GetString("value"),
			Label:       typed.GetString("label"),
			Description: typed.GetString("description"),
			Icon:        typed.GetString("icon"),
			Group:       typed.GetString("group"),
			Href:        typed.GetString("href"),
		}

	case map[string]any:
		return ParseLookupCode(mapof.Any(typed))

	case map[string]string:
		return ParseLookupCode(mapof.String(typed))
	}

	return LookupCode{}
}

// NewLookupCode creates a new LookupCode from a string
func NewLookupCode(value string) LookupCode {
	return LookupCode{
		Value: value,
		Label: value,
	}
}

// ID returns the unique ID of the LookupCode, allowing them to
// be used as a set.Value
func (lookupCode LookupCode) ID() string {
	return lookupCode.Value
}

// GetLookupCodes returns a list of LookupCodes derived from:
// 1) an "enum" (string or slice-of-lookupCode) in the form element,
// 2) a "datasource" value that is looked up in the lookupProvider
// 3) a value enumerated in the schema
//
// The boolean value is TRUE if this comes from a WritableLookupGroup
func GetLookupCodes(element *Element, schemaElement schema.Element, lookupProvider LookupProvider) ([]LookupCode, bool) {

	// RULE: A nil Element has no options, which leaves only the values enumerated in the schema
	if element == nil {
		element = &Element{}
	}

	// If we have a valid LookupProvider, then try to use it to generate lookup codes first
	if lookupProvider != nil {
		if provider, ok := element.Options.GetStringOK("provider", nil); ok {

			// Group may be nil when the provider does not recognize this name; fall through if so
			if group := lookupProvider.Group(provider); group != nil {
				_, isWritable := group.(WritableLookupGroup)
				return group.Get(), isWritable
			}
		}
	}

	// If an "enum" option is present, then try to use it to generate LookupCodes
	if enumValue, ok := element.Options.GetAnyOK("enum", nil); ok {

		switch typed := enumValue.(type) {

		case string:
			return slice.Map(strings.Split(typed, ","), NewLookupCode), false

		case sliceof.Object[LookupCode]:
			return typed, false

		case []LookupCode:
			return typed, false

		case []string:
			return slice.Map(typed, NewLookupCode), false

		case []any:
			return slice.Map(typed, ParseLookupCode), false
		}
	}

	// Last, if we have a schemaElement (type definition), then try to use it to generate lookup codes
	if schemaElement != nil {
		enum := getSchemaEnumeration(schemaElement)
		return slice.Map(enum, NewLookupCode), false
	}

	// Fall through to "no options available"
	return make([]LookupCode, 0), false
}

// getSchemaEnumeration returns the enumerated values declared by a schema element,
// descending into an Array's Items, or an empty slice when it declares none.
func getSchemaEnumeration(schemaElement schema.Element) []string {

	switch s := schemaElement.(type) {

	case schema.Array:
		return getSchemaEnumeration(s.Items)

	case schema.Integer:
		return convert.SliceOfString(s.Enum)

	case schema.Number:
		return formatValues(s.Enum)

	case schema.String:
		return s.Enum
	}

	return make([]string, 0) // This should probably never happen.
}
