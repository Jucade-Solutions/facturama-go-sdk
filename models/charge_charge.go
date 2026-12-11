// Code generated from the Facturama .NET SDK (Facturama/Models). DO NOT EDIT BY HAND.

package models

import (
	"github.com/Jucade-Solutions/facturama-go-sdk/datetime"
)

// Charge corresponds to the C# class Charge.
type Charge struct {
	Id                    string         `json:"Id,omitempty"`
	InvoiceData           *InvoiceData   `json:"InvoiceData,omitempty"`
	PaymentType           string         `json:"PaymentType,omitempty"`
	CardId                string         `json:"CardId,omitempty"`
	PromoCode             string         `json:"PromoCode,omitempty"`
	Items                 []*ChargeItem  `json:"Items,omitempty"`
	TotalAmount           float64        `json:"TotalAmount"`
	Description           string         `json:"Description,omitempty"`
	Date                  datetime.Local `json:"Date"`
	Status                string         `json:"Status,omitempty"`
	PaymentReceiptPdfUrl  string         `json:"PaymentReceiptPdfUrl,omitempty"`
	PaymentReceiptHtmlUrl string         `json:"PaymentReceiptHtmlUrl,omitempty"`
	Iva                   float64        `json:"Iva"`
	Discount              float64        `json:"Discount"`
	Subtotal              float64        `json:"Subtotal"`
	Reference             string         `json:"Reference,omitempty"`
}
