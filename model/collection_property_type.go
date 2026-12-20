package model

import (
	"encoding/json"
	"fmt"
)

// The abstract base type for map and array properties, which are declared directly at the property instead of as a separate definition.
// CollectionPropertyTypeVariant is implemented by ArrayPropertyType, MapPropertyType
type CollectionPropertyTypeVariant interface {
	isCollectionPropertyType()
}

func (ArrayPropertyType) isCollectionPropertyType() {}
func (MapPropertyType) isCollectionPropertyType() {}

// CollectionPropertyType is a discriminated union, use a type switch on the value to access the variant
type CollectionPropertyType struct {
	Value CollectionPropertyTypeVariant
}

func (u CollectionPropertyType) MarshalJSON() ([]byte, error) {
	return json.Marshal(u.Value)
}

func (u *CollectionPropertyType) UnmarshalJSON(data []byte) error {
	var head struct {
		Discriminator string `json:"type"`
	}
	if err := json.Unmarshal(data, &head); err != nil {
		return err
	}

	switch head.Discriminator {
	case "array":
		var value ArrayPropertyType
		err := json.Unmarshal(data, &value)
		u.Value = value
		return err
	case "map":
		var value MapPropertyType
		err := json.Unmarshal(data, &value)
		u.Value = value
		return err
	}

	return fmt.Errorf("unknown type of CollectionPropertyType: %q", head.Discriminator)
}

