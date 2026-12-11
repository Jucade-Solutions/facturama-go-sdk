// Code generated from the Facturama .NET SDK (Facturama/Models). DO NOT EDIT BY HAND.

package models

// RelatedDocument corresponds to the C# class RelatedDocument.
type RelatedDocument struct {
	Uuid                  string  `json:"Uuid,omitempty"`
	Serie                 string  `json:"Serie,omitempty"`
	Folio                 string  `json:"Folio,omitempty"`
	Currency              string  `json:"Currency,omitempty"`
	ExchangeRate          float64 `json:"ExchangeRate"`
	PaymentMethod         string  `json:"PaymentMethod,omitempty"`
	PartialityNumber      int     `json:"PartialityNumber"`
	PreviousBalanceAmount float64 `json:"PreviousBalanceAmount"`
	AmountPaid            float64 `json:"AmountPaid"`
}
