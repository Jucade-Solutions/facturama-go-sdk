// Code generated from the Facturama .NET SDK (Facturama/Models). DO NOT EDIT BY HAND.

package models

import (
	"github.com/Jucade-Solutions/facturama-go-sdk/datetime"
)

// ResponseCsd corresponds to the C# class Csd, which inherits from Request.Csd.
type ResponseCsd struct {
	Csd
	UploadDate datetime.Local `json:"UploadDate"`
}
