// Code generated from the Facturama .NET SDK (Facturama/Models). DO NOT EDIT BY HAND.

package models

// Retirement corresponds to the C# class Retirement.
type Retirement struct {
	TotalASinglePayment  *float64 `json:"TotalASinglePayment,omitempty"`
	TotalParciality      *float64 `json:"TotalParciality,omitempty"`
	DailyAmount          *float64 `json:"DailyAmount,omitempty"`
	AccumulatedIncome    float64  `json:"AccumulatedIncome"`
	NonAccumulatedIncome float64  `json:"NonAccumulatedIncome"`
}
