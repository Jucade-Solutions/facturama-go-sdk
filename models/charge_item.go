// Code generated from the Facturama .NET SDK (Facturama/Models). DO NOT EDIT BY HAND.

package models

// ChargeItem corresponds to the C# class Item.
type ChargeItem struct {
	ProductId   string  `json:"ProductId,omitempty"`
	Quantity    int     `json:"Quantity"`
	Description string  `json:"Description,omitempty"`
	Amount      float64 `json:"Amount"`
	Price       float64 `json:"Price"`
	Subtotal    float64 `json:"Subtotal"`
	Iva         float64 `json:"Iva"`
}
