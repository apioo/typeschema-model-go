package model

import (
	"encoding/json"
)

// A property which holds a map (dictionary) with arbitrary string keys, where all values have the same type.
type MapPropertyType struct {
    Deprecated *bool `json:"deprecated,omitempty"`
    Description *string `json:"description,omitempty"`
    Nullable *bool `json:"nullable,omitempty"`
    Schema *PropertyType `json:"schema,omitempty"`
}

func (v MapPropertyType) MarshalJSON() ([]byte, error) {
	type alias MapPropertyType
	return json.Marshal(struct {
		Discriminator string `json:"type"`
		alias
	}{"map", alias(v)})
}

