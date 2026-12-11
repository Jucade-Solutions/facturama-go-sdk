// Code generated from the Facturama .NET SDK (Facturama/Models). DO NOT EDIT BY HAND.

package models

// Commodity corresponds to the C# class Commodity.
type Commodity struct {
	IdentificationNumber string                  `json:"IdentificationNumber,omitempty"`
	TariffFraction       string                  `json:"TariffFraction,omitempty"`
	CustomsQuantity      string                  `json:"CustomsQuantity,omitempty"`
	CustomsUnit          string                  `json:"CustomsUnit,omitempty"`
	CustomsUnitValue     *float64                `json:"CustomsUnitValue,omitempty"`
	ValueInDolar         float64                 `json:"ValueInDolar"`
	SpecificDescriptions []*SpecificDescriptions `json:"SpecificDescriptions,omitempty"`
}
