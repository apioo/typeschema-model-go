package model

// A boolean value: true or false.
type BooleanPropertyType struct {
    Type string `json:"type"`
    Deprecated bool `json:"deprecated"`
    Description string `json:"description"`
    Nullable bool `json:"nullable"`
    Default bool `json:"default"`
}

