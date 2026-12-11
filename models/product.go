// Code generated from the Facturama .NET SDK (Facturama/Models). DO NOT EDIT BY HAND.

package models

// Product corresponds to the C# class Product.
type Product struct {
	Id                   string  `json:"Id,omitempty"`
	Unit                 string  `json:"Unit,omitempty"`
	UnitCode             string  `json:"UnitCode,omitempty"`
	IdentificationNumber string  `json:"IdentificationNumber,omitempty"`
	Name                 string  `json:"Name,omitempty"`
	Description          string  `json:"Description,omitempty"`
	Price                float64 `json:"Price"`
	CodeProdServ         string  `json:"CodeProdServ,omitempty"`
	CuentaPredial        string  `json:"CuentaPredial,omitempty"`
	ObjetoImp            string  `json:"ObjetoImp,omitempty"`
	Taxes                []*Tax  `json:"Taxes,omitempty"`
}
