package model

import (
	"encoding/json"
)

// A text value, optionally with a specific format.
type StringPropertyType struct {
    Deprecated *bool `json:"deprecated,omitempty"`
    Description *string `json:"description,omitempty"`
    Nullable *bool `json:"nullable,omitempty"`
    Default *string `json:"default,omitempty"`
    Format *string `json:"format,omitempty"`
}

func (v StringPropertyType) MarshalJSON() ([]byte, error) {
	type alias StringPropertyType
	return json.Marshal(struct {
		Discriminator string `json:"type"`
		alias
	}{"string", alias(v)})
}

