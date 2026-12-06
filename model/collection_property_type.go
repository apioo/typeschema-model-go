package model

// The abstract base type for map and array properties, which are declared directly at the property instead of as a separate definition.
type CollectionPropertyType struct {
    Deprecated bool `json:"deprecated"`
    Description string `json:"description"`
    Nullable bool `json:"nullable"`
    Type string `json:"type"`
    Schema *PropertyType `json:"schema"`
}

