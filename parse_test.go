package form

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestUnmarshalMap(t *testing.T) {

	elementMap := map[string]any{
		"type":     "text",
		"path":     "name",
		"label":    "Name",
		"readOnly": true,
	}

	element, err := Parse(elementMap)

	require.NoError(t, err)
	require.Equal(t, "text", element.Type)
	require.Equal(t, "name", element.Path)
	require.Equal(t, "Name", element.Label)
	require.True(t, element.ReadOnly)
}

// mapSource is a type that hands its form over as a map
type mapSource map[string]any

// UnmarshalMap returns the form as a map
func (source mapSource) UnmarshalMap() map[string]any { return source }

// TestParse_ErrorReturnsEmpty confirms that a failed Parse returns an empty Element, and not the part it had read
func TestParse_ErrorReturnsEmpty(t *testing.T) {

	badJSON := `{"type":"text","label":"Name","path":true}`
	badMap := map[string]any{"type": "text", "label": "Name", "children": []any{"not a form"}}

	// A good form still parses from the same type
	element, err := Parse(mapSource{"type": "text"})
	require.NoError(t, err)
	require.Equal(t, "text", element.Type)

	for _, data := range []any{badJSON, []byte(badJSON), badMap, mapSource(badMap), 42} {
		element, err := Parse(data)
		require.Error(t, err)
		require.Equal(t, Element{}, element)
	}
}
