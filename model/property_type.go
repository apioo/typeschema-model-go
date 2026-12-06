package model

// The abstract base type for the types of struct properties, array items and map values. It contains the fields which all of them share.
type PropertyType struct {
    Deprecated bool `json:"deprecated"`
    Description string `json:"description"`
    Nullable bool `json:"nullable"`
    Type string `json:"type"`
}

