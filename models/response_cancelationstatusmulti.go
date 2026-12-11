// Code generated from the Facturama .NET SDK (Facturama/Models). DO NOT EDIT BY HAND.

package models

// CancelationStatusMulti corresponds to the C# class CancelationStatusMulti.
type CancelationStatusMulti struct {
	Status          string `json:"Status,omitempty"`
	Message         string `json:"Message,omitempty"`
	IsCancelable    string `json:"IsCancelable,omitempty"`
	Uuid            string `json:"Uuid,omitempty"`
	RequestDate     string `json:"RequestDate,omitempty"`
	AcuseXmlBase64  string `json:"AcuseXmlBase64,omitempty"`
	ExpirationDate  string `json:"ExpirationDate,omitempty"`
	CancelationDate string `json:"CancelationDate,omitempty"`
}
