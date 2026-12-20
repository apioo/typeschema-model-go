package model

import (
	"encoding/json"
)

// A boolean value: true or false.
type BooleanPropertyType struct {
    Deprecated *bool `json:"deprecated,omitempty"`
    Description *string `json:"description,omitempty"`
    Nullable *bool `json:"nullable,omitempty"`
    Default *bool `json:"default,omitempty"`
}

func (v BooleanPropertyType) MarshalJSON() ([]byte, error) {
	type alias BooleanPropertyType
	return json.Marshal(struct {
		Discriminator string `json:"type"`
		alias
	}{"boolean", alias(v)})
}

