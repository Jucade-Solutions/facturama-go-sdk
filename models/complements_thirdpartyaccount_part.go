// Code generated from the Facturama .NET SDK (Facturama/Models). DO NOT EDIT BY HAND.

package models

// Part corresponds to the C# class Part.
type Part struct {
	Quantity             float64               `json:"Quantity"`
	Unit                 string                `json:"Unit,omitempty"`
	IdentificationNumber string                `json:"IdentificationNumber,omitempty"`
	Description          string                `json:"Description,omitempty"`
	UnitPrce             *float64              `json:"UnitPrce,omitempty"`
	Amount               *float64              `json:"Amount,omitempty"`
	CustomsInformation   []*CustomsInformation `json:"CustomsInformation,omitempty"`
}
