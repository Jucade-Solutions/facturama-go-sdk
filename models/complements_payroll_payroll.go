// Code generated from the Facturama .NET SDK (Facturama/Models). DO NOT EDIT BY HAND.

package models

import (
	"github.com/Jucade-Solutions/facturama-go-sdk/datetime"
)

// Payroll corresponds to the C# class Payroll.
type Payroll struct {
	Issuer             *PayrollIssuer      `json:"Issuer,omitempty"`
	Employee           *Employee           `json:"Employee,omitempty"`
	Perceptions        *PayrollPerceptions `json:"Perceptions,omitempty"`
	Deductions         *PayrollDeductions  `json:"Deductions,omitempty"`
	OtherPayments      []*OtherPayment     `json:"OtherPayments,omitempty"`
	Incapacities       []*Incapacity       `json:"Incapacities,omitempty"`
	Type               string              `json:"Type,omitempty"`
	PaymentDate        datetime.Local      `json:"PaymentDate"`
	InitialPaymentDate datetime.Local      `json:"InitialPaymentDate"`
	FinalPaymentDate   datetime.Local      `json:"FinalPaymentDate"`
	DaysPaid           float64             `json:"DaysPaid"`
	DailySalary        float64             `json:"DailySalary"`
	BaseSalary         float64             `json:"BaseSalary"`
}
