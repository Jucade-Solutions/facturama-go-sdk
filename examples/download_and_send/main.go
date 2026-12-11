// Command download_and_send downloads a CFDI as PDF and XML and sends it by e-mail.
//
// Usage: download_and_send <cfdi-id> <email>
// Credentials are read from FACTURAMA_USER and FACTURAMA_PASSWORD.
package main

import (
	"fmt"
	"log"
	"os"

	facturama "github.com/Jucade-Solutions/facturama-go-sdk"
)

func main() {
	if len(os.Args) != 3 {
		log.Fatal("usage: download_and_send <cfdi-id> <email>")
	}
	id, email := os.Args[1], os.Args[2]
	api := facturama.New(os.Getenv("FACTURAMA_USER"), os.Getenv("FACTURAMA_PASSWORD"))

	if err := api.Cfdis.SavePDF(id+".pdf", id, facturama.InvoiceTypeIssued); err != nil {
		log.Fatalf("pdf: %v", err)
	}
	if err := api.Cfdis.SaveXML(id+".xml", id, facturama.InvoiceTypeIssued); err != nil {
		log.Fatalf("xml: %v", err)
	}

	ok, err := api.Cfdis.SendByMail(id, email, "Su factura", facturama.InvoiceTypeIssued)
	if err != nil {
		log.Fatalf("sending mail: %v", err)
	}
	fmt.Printf("saved %s.pdf and %s.xml; mail sent: %v\n", id, id, ok)
}
