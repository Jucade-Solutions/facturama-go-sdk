// Code generated from the Facturama .NET SDK (Facturama/Models). DO NOT EDIT BY HAND.

package models

// Tax corresponds to the C# class Tax.
type Tax struct {
	Total        float64 `json:"Total"`
	Name         string  `json:"Name,omitempty"`
	Base         float64 `json:"Base"`
	Rate         float64 `json:"Rate"`
	IsRetention  bool    `json:"IsRetention"`
	IsQuota      bool    `json:"IsQuota"`
	IsFederalTax bool    `json:"IsFederalTax"`
}
