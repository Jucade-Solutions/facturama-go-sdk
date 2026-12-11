// Code generated from the Facturama .NET SDK (Facturama/Models). DO NOT EDIT BY HAND.

package models

// Recipient corresponds to the C# class Recipient.
type Recipient struct {
	NumRegIdTrib string                 `json:"NumRegIdTrib,omitempty"`
	Name         string                 `json:"Name,omitempty"`
	Addresses    []*ForeignTradeAddress `json:"Addresses,omitempty"`
}
