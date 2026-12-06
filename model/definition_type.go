package model

// The abstract base type for all entries under 'definitions'. A definition is either a struct, a map or an array. It contains the fields which all of them share.
type DefinitionType struct {
    Deprecated bool `json:"deprecated"`
    Description string `json:"description"`
    Type string `json:"type"`
}

