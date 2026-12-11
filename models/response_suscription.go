// Code generated from the Facturama .NET SDK (Facturama/Models). DO NOT EDIT BY HAND.

package models

import (
	"github.com/Jucade-Solutions/facturama-go-sdk/datetime"
)

// Suscription corresponds to the C# class Suscription.
type Suscription struct {
	Plan           string          `json:"Plan,omitempty"`
	RefInvoiceId   string          `json:"RefInvoiceId,omitempty"`
	CardId         string          `json:"CardId,omitempty"`
	CurrentFolios  string          `json:"CurrentFolios,omitempty"`
	CreationDate   datetime.Offset `json:"CreationDate"`
	ExpirationDate datetime.Offset `json:"ExpirationDate"`
	Amount         float64         `json:"Amount"`
}
