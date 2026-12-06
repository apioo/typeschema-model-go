package model

// A property which holds a map (dictionary) with arbitrary string keys, where all values have the same type.
type MapPropertyType struct {
    Deprecated bool `json:"deprecated"`
    Description string `json:"description"`
    Nullable bool `json:"nullable"`
    Type string `json:"type"`
    Schema *PropertyType `json:"schema"`
}

