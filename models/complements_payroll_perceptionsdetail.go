// Code generated from the Facturama .NET SDK (Facturama/Models). DO NOT EDIT BY HAND.

package models

// PerceptionsDetail corresponds to the C# class PerceptionsDetail.
type PerceptionsDetail struct {
	ActionsOrTitles *ActionsOrTitles `json:"ActionsOrTitles,omitempty"`
	ExtraHours      []*ExtraHour     `json:"ExtraHours,omitempty"`
	PerceptionType  string           `json:"PerceptionType,omitempty"`
	Code            string           `json:"Code,omitempty"`
	Description     string           `json:"Description,omitempty"`
	TaxedAmount     float64          `json:"TaxedAmount"`
	ExemptAmount    float64          `json:"ExemptAmount"`
}
