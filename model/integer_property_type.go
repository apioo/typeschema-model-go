package model

import (
	"encoding/json"
)

// A whole number without a fractional part.
type IntegerPropertyType struct {
    Deprecated *bool `json:"deprecated,omitempty"`
    Description *string `json:"description,omitempty"`
    Nullable *bool `json:"nullable,omitempty"`
    Default *int `json:"default,omitempty"`
}

func (v IntegerPropertyType) MarshalJSON() ([]byte, error) {
	type alias IntegerPropertyType
	return json.Marshal(struct {
		Discriminator string `json:"type"`
		alias
	}{"integer", alias(v)})
}

