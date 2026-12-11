// Code generated from the Facturama .NET SDK (Facturama/Models). DO NOT EDIT BY HAND.

package models

// ModelException corresponds to the C# class ModelException.
type ModelException struct {
	Message string              `json:"Message,omitempty"`
	Details map[string][]string `json:"ModelState,omitempty"`
}
