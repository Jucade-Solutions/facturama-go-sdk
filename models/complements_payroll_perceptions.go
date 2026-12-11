// Code generated from the Facturama .NET SDK (Facturama/Models). DO NOT EDIT BY HAND.

package models

// PayrollPerceptions corresponds to the C# class Perceptions.
type PayrollPerceptions struct {
	Details         []*PerceptionsDetail `json:"Details,omitempty"`
	Retirement      *Retirement          `json:"Retirement,omitempty"`
	Indemnification *Indemnification     `json:"Indemnification,omitempty"`
}
