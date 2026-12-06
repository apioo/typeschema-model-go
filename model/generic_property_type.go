package model

// A placeholder for a type which is not fixed yet. The concrete type is chosen through the 'template' of a reference which points to the surrounding definition.
type GenericPropertyType struct {
    Deprecated bool `json:"deprecated"`
    Description string `json:"description"`
    Nullable bool `json:"nullable"`
    Type string `json:"type"`
    Name string `json:"name"`
}

