package model

// An ordered list where all items have the same type.
type ArrayDefinitionType struct {
    Schema *PropertyType `json:"schema"`
    Type string `json:"type"`
    Deprecated bool `json:"deprecated"`
    Description string `json:"description"`
}

