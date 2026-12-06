package model

// A reference to a type which is defined under 'definitions', either in this document or in an imported one.
type ReferencePropertyType struct {
    Deprecated bool `json:"deprecated"`
    Description string `json:"description"`
    Nullable bool `json:"nullable"`
    Type string `json:"type"`
    Target string `json:"target"`
    Template map[string]string `json:"template"`
}

