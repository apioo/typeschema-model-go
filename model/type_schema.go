package model

// The top-level object of a TypeSchema document. It contains the imports, the definitions and the name of the root definition.
type TypeSchema struct {
    Definitions map[string]DefinitionType `json:"definitions"`
    Import map[string]string `json:"import"`
    Root string `json:"root"`
}

