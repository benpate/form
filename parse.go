package form

import (
	"encoding/json"

	"github.com/benpate/derp"
)

// Parse attempts to convert a value into a Form.
// Currently supports map[string]any, []byte, string, and UnmarshalMaper interface.
func Parse(data any) (Element, error) {

	const location = "form.Parse"

	switch typedData := data.(type) {

	case Element:
		return typedData, nil

	case UnmarshalMaper:

		result := Element{}

		if err := result.UnmarshalMap(typedData.UnmarshalMap()); err != nil {
			return Element{}, derp.Wrap(err, location, "Invalid form data")
		}

		return result, nil

	case map[string]any:

		result := Element{}

		if err := result.UnmarshalMap(typedData); err != nil {
			return Element{}, derp.Wrap(err, location, "Invalid form data")
		}

		return result, nil

	case []byte:

		result := Element{}

		if err := json.Unmarshal(typedData, &result); err != nil {
			return Element{}, derp.Wrap(err, location, "Invalid JSON", string(typedData))
		}

		return result, nil

	case string:

		result := Element{}

		if err := json.Unmarshal([]byte(typedData), &result); err != nil {
			return Element{}, derp.Wrap(err, location, "Invalid JSON", typedData)
		}

		return result, nil
	}

	return Element{}, derp.Internal(location, "Cannot Parse Value: Unknown Datatype", data)
}
