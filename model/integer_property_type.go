package model

// A whole number without a fractional part.
type IntegerPropertyType struct {
    Type string `json:"type"`
    Deprecated bool `json:"deprecated"`
    Description string `json:"description"`
    Nullable bool `json:"nullable"`
    Default int `json:"default"`
}

