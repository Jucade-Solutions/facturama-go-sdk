// Code generated from the Facturama .NET SDK (Facturama/Models). DO NOT EDIT BY HAND.

package models

// OtherPayment corresponds to the C# class OtherPayment.
type OtherPayment struct {
	EmploymentSubsidy *EmploymentSubsidy `json:"EmploymentSubsidy,omitempty"`
	Compensation      *Compensation      `json:"Compensation,omitempty"`
	OtherPaymentType  string             `json:"OtherPaymentType,omitempty"`
	Code              string             `json:"Code,omitempty"`
	Description       string             `json:"Description,omitempty"`
	Amount            float64            `json:"Amount"`
}
