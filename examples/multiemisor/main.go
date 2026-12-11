// Command multiemisor lists the SAT currencies and CFDI Lite documents of the
// API Multiemisor. Credentials are read from FACTURAMA_USER and FACTURAMA_PASSWORD.
package main

import (
	"fmt"
	"log"
	"os"

	facturama "github.com/Jucade-Solutions/facturama-go-sdk"
)

func main() {
	m := facturama.NewMultiemisor(os.Getenv("FACTURAMA_USER"), os.Getenv("FACTURAMA_PASSWORD"))

	currencies, err := m.Catalogs.Currencies()
	if err != nil {
		log.Fatalf("currencies: %v", err)
	}
	fmt.Printf("%d currencies available\n", len(currencies))

	lite, err := m.Cfdis.ListByKeyword("", facturama.CfdiStatusActive)
	if err != nil {
		log.Fatalf("listing CFDI Lite: %v", err)
	}
	fmt.Printf("%d active CFDI Lite documents\n", len(lite))
}
