package model

// The abstract base type for map and array definitions, which contain any number of values of the same type.
type CollectionDefinitionType struct {
    Deprecated bool `json:"deprecated"`
    Description string `json:"description"`
    Type string `json:"type"`
    Schema *PropertyType `json:"schema"`
}

