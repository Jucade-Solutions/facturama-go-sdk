// Code generated from the Facturama .NET SDK (Facturama/Models). DO NOT EDIT BY HAND.

package models

import (
	"github.com/Jucade-Solutions/facturama-go-sdk/datetime"
)

// CfdiSearchResults corresponds to the C# class CfdiSearchResults.
type CfdiSearchResults struct {
	Id            string          `json:"Id,omitempty"`
	CfdiType      string          `json:"CfdiType,omitempty"`
	Type          string          `json:"Type,omitempty"`
	Folio         string          `json:"Folio,omitempty"`
	Serie         string          `json:"Serie,omitempty"`
	TaxName       string          `json:"TaxName,omitempty"`
	Rfc           string          `json:"Rfc,omitempty"`
	RfcIssuer     string          `json:"RfcIssuer,omitempty"`
	Date          datetime.Offset `json:"Date"`
	Subtotal      float64         `json:"Subtotal"`
	Total         float64         `json:"Total"`
	Uuid          string          `json:"Uuid,omitempty"`
	Email         string          `json:"Email,omitempty"`
	IsActive      bool            `json:"IsActive"`
	PaymentMethod string          `json:"PaymentMethod,omitempty"`
	OrderNumber   string          `json:"OrderNumber,omitempty"`
	Status        string          `json:"Status,omitempty"`
	EmailSent     bool            `json:"EmailSent"`
}
