package model

// An object with a fixed set of named properties, like a class or record. Each property has its own type, and a struct can inherit properties from a parent struct.
type StructDefinitionType struct {
    Deprecated bool `json:"deprecated"`
    Description string `json:"description"`
    Type string `json:"type"`
    Base bool `json:"base"`
    Discriminator string `json:"discriminator"`
    Mapping map[string]string `json:"mapping"`
    Parent *ReferencePropertyType `json:"parent"`
    Properties map[string]PropertyType `json:"properties"`
}

