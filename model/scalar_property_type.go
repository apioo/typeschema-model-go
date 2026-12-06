package model

// The abstract base type for properties which hold a single simple value: string, integer, number or boolean.
type ScalarPropertyType struct {
    Deprecated bool `json:"deprecated"`
    Description string `json:"description"`
    Nullable bool `json:"nullable"`
    Type string `json:"type"`
}

