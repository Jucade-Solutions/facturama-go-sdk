// Code generated from the Facturama .NET SDK (Facturama/Models). DO NOT EDIT BY HAND.

package models

// Item corresponds to the C# class Item.
type Item struct {
	ProductId            string             `json:"IdProduct,omitempty"`
	ProductCode          string             `json:"ProductCode,omitempty"`
	SKU                  string             `json:"SKU,omitempty"`
	IdentificationNumber string             `json:"IdentificationNumber,omitempty"`
	Description          string             `json:"Description,omitempty"`
	Unit                 string             `json:"Unit,omitempty"`
	UnitCode             string             `json:"UnitCode,omitempty"`
	UnitPrice            float64            `json:"UnitPrice"`
	Quantity             float64            `json:"Quantity"`
	Subtotal             float64            `json:"Subtotal"`
	TaxObject            string             `json:"TaxObject,omitempty"`
	ThirdPartyAccount    *ThirdPartyAccount `json:"ThirdPartyAccount,omitempty"`
	Discount             *float64           `json:"Discount,omitempty"`
	Taxes                []*Tax             `json:"Taxes,omitempty"`
	PropertyTaxIDNumber  []string           `json:"PropertyTaxIDNumber,omitempty"`
	NumerosPedimento     []string           `json:"NumerosPedimento,omitempty"`
	Total                float64            `json:"Total"`
	Complement           *ItemComplement    `json:"Complement,omitempty"`
}
