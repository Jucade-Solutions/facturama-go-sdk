// Code generated from the Facturama .NET SDK (Facturama/Models). DO NOT EDIT BY HAND.

package models

// Intereses corresponds to the C# class Intereses.
type Intereses struct {
	Version           string                     `json:"Version,omitempty"`
	SistFinanciero    InteresesSistFinanciero    `json:"SistFinanciero"`
	RetiroAORESRetInt InteresesRetiroAORESRetInt `json:"RetiroAORESRetInt"`
	OperFinancDerivad InteresesOperFinancDerivad `json:"OperFinancDerivad"`
	MontIntNominal    float64                    `json:"MontIntNominal"`
	MontIntReal       float64                    `json:"MontIntReal"`
	Perdida           float64                    `json:"Perdida"`
}

// InteresesSistFinanciero corresponds to the C# enum InteresesSistFinanciero.
type InteresesSistFinanciero string

const (
	InteresesSistFinancieroSI InteresesSistFinanciero = "SI"
	InteresesSistFinancieroNO InteresesSistFinanciero = "NO"
)

// InteresesRetiroAORESRetInt corresponds to the C# enum InteresesRetiroAORESRetInt.
type InteresesRetiroAORESRetInt string

const (
	InteresesRetiroAORESRetIntSI InteresesRetiroAORESRetInt = "SI"
	InteresesRetiroAORESRetIntNO InteresesRetiroAORESRetInt = "NO"
)

// InteresesOperFinancDerivad corresponds to the C# enum InteresesOperFinancDerivad.
type InteresesOperFinancDerivad string

const (
	InteresesOperFinancDerivadSI InteresesOperFinancDerivad = "SI"
	InteresesOperFinancDerivadNO InteresesOperFinancDerivad = "NO"
)
