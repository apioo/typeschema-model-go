package model

import (
	"encoding/json"
)

// A property which accepts any JSON value: object, array, string, number, boolean or null.
type AnyPropertyType struct {
    Deprecated *bool `json:"deprecated,omitempty"`
    Description *string `json:"description,omitempty"`
    Nullable *bool `json:"nullable,omitempty"`
}

func (v AnyPropertyType) MarshalJSON() ([]byte, error) {
	type alias AnyPropertyType
	return json.Marshal(struct {
		Discriminator string `json:"type"`
		alias
	}{"any", alias(v)})
}

