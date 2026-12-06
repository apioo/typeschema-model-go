package model

// A number which can have a fractional part (floating-point or decimal).
type NumberPropertyType struct {
    Type string `json:"type"`
    Deprecated bool `json:"deprecated"`
    Description string `json:"description"`
    Nullable bool `json:"nullable"`
    Default float64 `json:"default"`
}

