// Code generated from the Facturama .NET SDK (Facturama/Models). DO NOT EDIT BY HAND.

package models

import (
	"github.com/Jucade-Solutions/facturama-go-sdk/datetime"
)

// TimbreFiscalDigital corresponds to the C# class TimbreFiscalDigital.
type TimbreFiscalDigital struct {
	Version          string         `json:"Version,omitempty"`
	Uuid             string         `json:"Uuid,omitempty"`
	FechaTimbrado    datetime.Local `json:"FechaTimbrado"`
	SelloCFD         string         `json:"SelloCFD,omitempty"`
	NoCertificadoSAT string         `json:"NoCertificadoSAT,omitempty"`
	SelloSAT         string         `json:"SelloSAT,omitempty"`
}
