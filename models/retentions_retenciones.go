// Code generated from the Facturama .NET SDK (Facturama/Models). DO NOT EDIT BY HAND.

package models

// Retenciones corresponds to the C# class Retenciones.
type Retenciones struct {
	FolioInt       string       `json:"FolioInt,omitempty"`
	FechaExp       string       `json:"FechaExp,omitempty"`
	CveRetenc      string       `json:"CveRetenc,omitempty"`
	DescRetenc     string       `json:"DescRetenc,omitempty"`
	Emisor         *Emisor      `json:"Emisor,omitempty"`
	Receptor       *Receptor    `json:"Receptor,omitempty"`
	Periodo        *Periodo     `json:"Periodo,omitempty"`
	Totales        *Totales     `json:"Totales,omitempty"`
	Complemento    *Complemento `json:"Complemento,omitempty"`
	Id             string       `json:"Id,omitempty"`
	CadenaOriginal string       `json:"CadenaOriginal,omitempty"`
	IsCanceled     bool         `json:"IsCanceled"`
	Sello          string       `json:"Sello,omitempty"`
	LugarExpRetenc string       `json:"LugarExpRetenc,omitempty"`
}
