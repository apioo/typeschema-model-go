package model

import (
	"encoding/json"
)

// A map (dictionary) with arbitrary string keys, where all values have the same type.
type MapDefinitionType struct {
    Deprecated *bool `json:"deprecated,omitempty"`
    Description *string `json:"description,omitempty"`
    Schema *PropertyType `json:"schema,omitempty"`
}

func (v MapDefinitionType) MarshalJSON() ([]byte, error) {
	type alias MapDefinitionType
	return json.Marshal(struct {
		Discriminator string `json:"type"`
		alias
	}{"map", alias(v)})
}

