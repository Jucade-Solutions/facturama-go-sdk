// Command create_cfdi creates a CFDI 4.0 in the Facturama sandbox (or production with -prod).
//
// Credentials are read from FACTURAMA_USER and FACTURAMA_PASSWORD.
package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"time"

	facturama "github.com/Jucade-Solutions/facturama-go-sdk"
	"github.com/Jucade-Solutions/facturama-go-sdk/datetime"
	"github.com/Jucade-Solutions/facturama-go-sdk/models"
)

func main() {
	prod := flag.Bool("prod", false, "use the production environment")
	flag.Parse()

	opts := []facturama.Option{}
	if *prod {
		opts = append(opts, facturama.WithProduction())
	}
	api := facturama.New(os.Getenv("FACTURAMA_USER"), os.Getenv("FACTURAMA_PASSWORD"), opts...)

	// The sandbox test RFC from the Facturama documentation.
	cfdi := &models.Cfdi{
		NameId:          "1",
		Date:            &datetime.Local{Time: time.Now()},
		Currency:        "MXN",
		ExpeditionPlace: "22000",
		PaymentForm:     "03",
		PaymentMethod:   "PUE",
		CfdiType:        models.CfdiTypeIngreso,
		Exportation:     "01",
		Receiver: &models.Receiver{
			Rfc:          "EKU9003173C9",
			Name:         "ESCUELA KEMPER URGATE",
			CfdiUse:      "G03",
			FiscalRegime: "601",
			TaxZipCode:   "65000",
		},
		Items: []*models.Item{{
			ProductCode: "10101501",
			UnitCode:    "H87",
			Unit:        "Pieza",
			Description: "Vaso de unicel",
			UnitPrice:   100,
			Quantity:    2,
			Subtotal:    200,
			TaxObject:   "02",
			Taxes: []*models.Tax{{
				Name:  "IVA",
				Base:  200,
				Rate:  0.16,
				Total: 32,
			}},
			Total: 232,
		}},
	}

	created, err := api.Cfdis.Create3(cfdi)
	if err != nil {
		log.Fatalf("creating CFDI: %v", err)
	}
	fmt.Println("CFDI created with id:", created.Id)
}
