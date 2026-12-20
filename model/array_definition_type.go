package model

import (
	"encoding/json"
)

// An ordered list where all items have the same type.
type ArrayDefinitionType struct {
    Schema *PropertyType `json:"schema,omitempty"`
    Deprecated *bool `json:"deprecated,omitempty"`
    Description *string `json:"description,omitempty"`
}

func (v ArrayDefinitionType) MarshalJSON() ([]byte, error) {
	type alias ArrayDefinitionType
	return json.Marshal(struct {
		Discriminator string `json:"type"`
		alias
	}{"array", alias(v)})
}

