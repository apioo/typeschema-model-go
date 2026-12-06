package model

// A map (dictionary) with arbitrary string keys, where all values have the same type.
type MapDefinitionType struct {
    Deprecated bool `json:"deprecated"`
    Description string `json:"description"`
    Type string `json:"type"`
    Schema *PropertyType `json:"schema"`
}

