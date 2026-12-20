package model

import (
	"encoding/json"
)

// A placeholder for a type which is not fixed yet. The concrete type is chosen through the 'template' of a reference which points to the surrounding definition.
type GenericPropertyType struct {
    Deprecated *bool `json:"deprecated,omitempty"`
    Description *string `json:"description,omitempty"`
    Nullable *bool `json:"nullable,omitempty"`
    Name *string `json:"name,omitempty"`
}

func (v GenericPropertyType) MarshalJSON() ([]byte, error) {
	type alias GenericPropertyType
	return json.Marshal(struct {
		Discriminator string `json:"type"`
		alias
	}{"generic", alias(v)})
}

