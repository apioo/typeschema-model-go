package model

// The top-level object of a TypeSchema document. It contains the imports, the definitions and the name of the root definition.
type TypeSchema struct {
    Definitions map[string]DefinitionType `json:"definitions,omitempty"`
    Import map[string]string `json:"import,omitempty"`
    Root *string `json:"root,omitempty"`
}

