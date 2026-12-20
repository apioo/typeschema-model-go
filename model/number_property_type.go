package model

import (
	"encoding/json"
)

// A number which can have a fractional part (floating-point or decimal).
type NumberPropertyType struct {
    Deprecated *bool `json:"deprecated,omitempty"`
    Description *string `json:"description,omitempty"`
    Nullable *bool `json:"nullable,omitempty"`
    Default *float64 `json:"default,omitempty"`
}

func (v NumberPropertyType) MarshalJSON() ([]byte, error) {
	type alias NumberPropertyType
	return json.Marshal(struct {
		Discriminator string `json:"type"`
		alias
	}{"number", alias(v)})
}

