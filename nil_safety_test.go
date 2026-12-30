package form

import (
	"net/url"
	"testing"

	"github.com/benpate/rosetta/mapof"
	"github.com/benpate/rosetta/schema"
	"github.com/stretchr/testify/require"
)

// pointerMaker is a LookupCodeMaker whose method reads a field, so it cannot run on a nil pointer
type pointerMaker struct {
	name string
}

// LookupCode implements the LookupCodeMaker interface
func (maker *pointerMaker) LookupCode() LookupCode {
	return NewLookupCode(maker.name)
}

// TestForm_NilReceiver confirms that every Form method is safe to call on a nil Form
func TestForm_NilReceiver(t *testing.T) {

	var form *Form

	// Methods that can fail return an error
	_, err := form.Editor(nil, nil)
	require.Error(t, err)

	_, err = form.Viewer(nil, nil)
	require.Error(t, err)

	require.Error(t, form.BuildEditor(nil, nil, nil))
	require.Error(t, form.BuildViewer(nil, nil, nil))
	require.Error(t, form.SetURLValues(mapof.NewAny(), url.Values{}, nil))
	require.Error(t, form.Validate())
	require.Error(t, form.UnmarshalJSON([]byte(`{}`)))

	// Methods that cannot fail return a zero value
	require.Equal(t, "", form.Encoding())
	require.Equal(t, "", form.OptionString("name"))
	require.Equal(t, 0, form.OptionInt("name"))
	require.False(t, form.OptionBool("name"))
}

// TestElement_NilReceiver confirms that every Element method is safe to call on a nil Element
func TestElement_NilReceiver(t *testing.T) {

	var element *Element
	s := schema.New(schema.Object{Properties: schema.ElementMap{"name": schema.String{}}})

	// Methods that can fail return an error
	require.Error(t, element.Edit(&Form{}, nil, nil, nil))
	require.Error(t, element.View(&Form{}, nil, nil, nil))
	require.Error(t, element.UnmarshalMap(map[string]any{"type": "text"}))

	widget, err := element.Widget()
	require.Error(t, err)
	require.Nil(t, widget)

	// Methods that cannot fail return a zero value
	require.Equal(t, "", element.Encoding())
	require.Nil(t, element.GetSchema(&s))
	require.Equal(t, "", element.GetString(mapof.Any{"name": "John"}, &s))
	require.Empty(t, element.GetSliceOfString(mapof.Any{"name": "John"}, &s))
	require.Empty(t, element.AllElements())
}

// TestLookupCode_NilReceiver confirms that a nil LookupCode has no properties to point to or set
func TestLookupCode_NilReceiver(t *testing.T) {

	var lookupCode *LookupCode

	pointer, ok := lookupCode.GetPointer("value")
	require.Nil(t, pointer)
	require.False(t, ok)

	require.False(t, lookupCode.SetString("value", "x"))
}

// TestUse_NilWidget confirms that a nil widget is reported as unrecognized when it is drawn
func TestUse_NilWidget(t *testing.T) {

	Use("nil-widget", nil)
	t.Cleanup(func() { delete(registry, "nil-widget") })

	element := Element{Type: "nil-widget"}

	widget, err := element.Widget()
	require.Error(t, err)
	require.Nil(t, widget)

	_, err = Editor(schema.Schema{}, element, nil, nil)
	require.Error(t, err)
	require.Equal(t, "", element.Encoding())
}

// TestGetLookupCodes_NilElement confirms that a missing Element still offers the schema's own values
func TestGetLookupCodes_NilElement(t *testing.T) {

	codes, isWritable := GetLookupCodes(nil, nil, nil)
	require.Empty(t, codes)
	require.False(t, isWritable)

	codes, isWritable = GetLookupCodes(nil, schema.String{Enum: []string{"red", "green"}}, nil)
	require.Equal(t, []LookupCode{NewLookupCode("red"), NewLookupCode("green")}, codes)
	require.False(t, isWritable)
}

// TestAsLookupCode_Nil confirms that a nil LookupCodeMaker converts to an empty LookupCode
func TestAsLookupCode_Nil(t *testing.T) {

	require.Equal(t, LookupCode{}, AsLookupCode[LookupCodeMaker](nil))
	require.Equal(t, LookupCode{}, AsLookupCode[*pointerMaker](nil))
	require.Equal(t, NewLookupCode("red"), AsLookupCode(&pointerMaker{name: "red"}))
}
