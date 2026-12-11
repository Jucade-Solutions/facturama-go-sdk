// Code generated from the Facturama .NET SDK (Facturama/Models). DO NOT EDIT BY HAND.

package models

// Indemnification corresponds to the C# class Indemnification.
type Indemnification struct {
	TotalPaid            float64 `json:"TotalPaid"`
	YearsOfService       int     `json:"YearsOfService"`
	LastMonthlySalaryOrd float64 `json:"LastMonthlySalaryOrd"`
	AccumulatedIncome    float64 `json:"AccumulatedIncome"`
	NonAccumulatedIncome float64 `json:"NonAccumulatedIncome"`
}
