// Code generated from the Facturama .NET SDK (Facturama/Models). DO NOT EDIT BY HAND.

package models

// ExtraHour corresponds to the C# class ExtraHour.
type ExtraHour struct {
	Days       int     `json:"Days"`
	HoursType  string  `json:"HoursType,omitempty"`
	ExtraHours int     `json:"ExtraHours"`
	PaidAmount float64 `json:"PaidAmount"`
}
