// Code generated from the Facturama .NET SDK (Facturama/Models). DO NOT EDIT BY HAND.

package models

import (
	"github.com/Jucade-Solutions/facturama-go-sdk/datetime"
)

// Employee corresponds to the C# class Employee.
type Employee struct {
	Outsourcing             []*Outsourcing  `json:"Outsourcing,omitempty"`
	Curp                    string          `json:"Curp,omitempty"`
	SocialSecurityNumber    string          `json:"SocialSecurityNumber,omitempty"`
	StartDateLaborRelations *datetime.Local `json:"StartDateLaborRelations,omitempty"`
	ContractType            string          `json:"ContractType,omitempty"`
	Unionized               bool            `json:"Unionized"`
	TypeOfJourney           string          `json:"TypeOfJourney,omitempty"`
	RegimeType              string          `json:"RegimeType,omitempty"`
	EmployeeNumber          string          `json:"EmployeeNumber,omitempty"`
	Department              string          `json:"Department,omitempty"`
	Position                string          `json:"Position,omitempty"`
	PositionRisk            string          `json:"PositionRisk,omitempty"`
	FrequencyPayment        string          `json:"FrequencyPayment,omitempty"`
	Bank                    string          `json:"Bank,omitempty"`
	BankAccount             string          `json:"BankAccount,omitempty"`
	BaseSalary              float64         `json:"BaseSalary"`
	DailySalary             *float64        `json:"DailySalary,omitempty"`
	FederalEntityKey        string          `json:"FederalEntityKey,omitempty"`
}
