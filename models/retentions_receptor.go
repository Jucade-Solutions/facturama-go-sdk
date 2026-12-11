// Code generated from the Facturama .NET SDK (Facturama/Models). DO NOT EDIT BY HAND.

package models

// Receptor corresponds to the C# class Receptor.
type Receptor struct {
	Nacionalidad string      `json:"Nacionalidad,omitempty"`
	Nacional     *Nacional   `json:"Nacional,omitempty"`
	Extranjero   *Extranjero `json:"Extranjero,omitempty"`
}
