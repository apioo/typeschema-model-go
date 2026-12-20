package model

import (
	"encoding/json"
)

// An object with a fixed set of named properties, like a class or record. Each property has its own type, and a struct can inherit properties from a parent struct.
type StructDefinitionType struct {
    Deprecated *bool `json:"deprecated,omitempty"`
    Description *string `json:"description,omitempty"`
    Base *bool `json:"base,omitempty"`
    Discriminator *string `json:"discriminator,omitempty"`
    Mapping map[string]string `json:"mapping,omitempty"`
    Parent *ReferencePropertyType `json:"parent,omitempty"`
    Properties map[string]PropertyType `json:"properties,omitempty"`
}

func (v StructDefinitionType) MarshalJSON() ([]byte, error) {
	type alias StructDefinitionType
	return json.Marshal(struct {
		Discriminator string `json:"type"`
		alias
	}{"struct", alias(v)})
}

