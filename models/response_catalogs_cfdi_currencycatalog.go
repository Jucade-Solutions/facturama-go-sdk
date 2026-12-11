// Code generated from the Facturama .NET SDK (Facturama/Models). DO NOT EDIT BY HAND.

package models

// CurrencyCatalog corresponds to the C# class CurrencyCatalog.
type CurrencyCatalog struct {
	Decimals      float64 `json:"Decimals"`
	PrecisionRate float64 `json:"PrecisionRate"`
}

// ProductServicesCatalog corresponds to the C# class ProductServicesCatalog.
type ProductServicesCatalog struct {
	IncludeIva  string `json:"IncludeIva,omitempty"`
	IncludeIeps string `json:"IncludeIeps,omitempty"`
	Complement  string `json:"Complement,omitempty"`
}

// CfdiTypesCatalog corresponds to the C# class CfdiTypesCatalog.
type CfdiTypesCatalog struct {
	NameId int `json:"NameId"`
}

// UnitCatalog corresponds to the C# class UnitCatalog.
type UnitCatalog struct {
	ShortName string `json:"ShortName,omitempty"`
}
