// Code generated from the Facturama .NET SDK (Facturama/Models). DO NOT EDIT BY HAND.

package models

import (
	"github.com/Jucade-Solutions/facturama-go-sdk/datetime"
)

// UploadCsdResponse corresponds to the C# class UploadCsdResponse.
type UploadCsdResponse struct {
	SerialNumber   string          `json:"SerialNumber,omitempty"`
	ExpirationDate datetime.Offset `json:"ExpirationDate"`
	Certificate    string          `json:"Certificate,omitempty"`
}
