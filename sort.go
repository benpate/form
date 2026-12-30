package form

import "reflect"

// SortLookupCodeByLabel is a sort function that works with the sort.Slice
// function.
func SortLookupCodeByLabel(a LookupCode, b LookupCode) int {

	if a.Label < b.Label {
		return -1
	}

	if a.Label > b.Label {
		return 1
	}

	return 0
}

// SortLookupCodeByGroupThenLabel is a sort function that works with the
// sort.Slice function.
func SortLookupCodeByGroupThenLabel(a LookupCode, b LookupCode) int {

	if a.Group < b.Group {
		return -1
	}

	if a.Group > b.Group {
		return 1
	}

	if a.Label < b.Label {
		return -1
	}

	if a.Label > b.Label {
		return 1
	}

	return 0
}

// LookupCodeMaker is an interface that wraps the LookupCode method
type LookupCodeMaker interface {
	// LookupCode returns the data from current object in the form of a form.LookupCode
	LookupCode() LookupCode
}

// AsLookupCode converts any object that implements the LookupCodeMaker interface
// into a LookupCode. A nil object returns an empty LookupCode.
func AsLookupCode[T LookupCodeMaker](maker T) LookupCode {

	value := reflect.ValueOf(maker)

	// RULE: A nil interface has no method to call
	if !value.IsValid() {
		return LookupCode{}
	}

	// RULE: A method called on a nil pointer panics when it reads a field
	if (value.Kind() == reflect.Pointer) && value.IsNil() {
		return LookupCode{}
	}

	return maker.LookupCode()
}
