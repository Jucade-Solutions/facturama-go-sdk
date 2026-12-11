// Code generated from the Facturama .NET SDK (Facturama/Models). DO NOT EDIT BY HAND.

package models

// CancelationStatus corresponds to the C# class CancelationStatus.
type CancelationStatus struct {
	Status         string `json:"Status,omitempty"`
	Message        string `json:"Message,omitempty"`
	IsCancelable   string `json:"IsCancelable,omitempty"`
	Uuid           string `json:"Uuid,omitempty"`
	RequestDate    string `json:"RequestDate,omitempty"`
	ResponseDate   string `json:"ResponseDate,omitempty"`
	ExpirationDate string `json:"ExpirationDate,omitempty"`
	AcuseXmlBase64 string `json:"AcuseXmlBase64,omitempty"`
}
