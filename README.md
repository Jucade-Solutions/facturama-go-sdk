# Facturama Go SDK

> Librería en Go para consumir la **API Web** y la **API Multiemisor** de [Facturama](https://api.facturama.mx/).

Es un port del [SDK oficial de .NET](https://github.com/Facturama/facturama-dotnet-sdk) de Facturama. Conserva la misma funcionalidad: los mismos endpoints, los mismos nombres de operación (traducidos a Go), los mismos modelos JSON y el mismo comportamiento de errores. Consulta la [guía de la API](https://apisandbox.facturama.mx/guias) para el significado de cada campo.

## Requisitos

- Go 1.22 o superior.
- Una cuenta de Facturama. Para pruebas usa el [ambiente Sandbox](https://dev.facturama.mx/api/login) y el RFC de prueba `EKU9003173C9` (ver [perfil fiscal](https://apisandbox.facturama.mx/guias/perfil-fiscal)).

## Instalación

```bash
go get github.com/Jucade-Solutions/facturama-go-sdk
```

## Inicio rápido

```go
package main

import (
	"fmt"
	"log"

	facturama "github.com/Jucade-Solutions/facturama-go-sdk"
	"github.com/Jucade-Solutions/facturama-go-sdk/models"
)

func main() {
	// Sandbox por defecto.
	api := facturama.New("usuario", "contraseña")

	// Producción:
	// api := facturama.New("usuario", "contraseña", facturama.WithProduction())

	perfil, err := api.Profile.Retrieve()
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(perfil)

	cfdi, err := api.Cfdis.Create3(&models.Cfdi{ /* ... */ })
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("UUID:", cfdi.Id)
}
```

Opciones de configuración:

| Opción | Equivale en .NET a | Descripción |
|---|---|---|
| `facturama.New(user, pass)` | `new FacturamaApi(user, pass)` | Sandbox (`https://apisandbox.facturama.mx/`). |
| `facturama.WithProduction()` | `isDevelopment: false` | Producción (`https://api.facturama.mx/`). |
| `facturama.WithBaseURL(url)` | `FacturamaApi(user, pass, url)` | URL base personalizada. |
| `facturama.WithHTTPClient(hc)` | `FacturamaApi(IHttpClient)` | Usa tu `*http.Client` (proxies, transportes, pruebas). |
| `facturama.WithTimeout(d)` | — | Timeout del cliente por defecto (100 s, como RestSharp). |

Las llamadas son síncronas. Para ejecutarlas en paralelo usa goroutines.

## Operaciones

### API Web (`facturama.New`)

| Servicio | Operaciones |
|---|---|
| `api.Cfdis` | `Create` (obsoleto, 2.2), `Create3` (4.0), `Create4`, `CreateRet`, `CreateRet2`, `Retrieve(id, tipo)`, `ListByKeyword(texto, estatus, tipo)`, `ListFiltered(CfdiFilter)`, `List()`, `Update(modelo, id)`, `Remove(id)` (obsoleto), `Cancel(id, motivo, uuidSustitucion)`, `CancelWithType(id, tipo, motivo, uuid)`, `GetFile(id, formato, tipo)`, `GetAcuse(id, formato, tipo)`, `SavePDF/SaveXML/SaveHTML(ruta, id, tipo)`, `SendByMail(id, correo, asunto, tipo)`, `Upload(xmlBase64)` |
| `api.Retention` | `Create`, `CreateRet`, `CreateRet2`, `Retrieve`, `ListByKeyword`, `List`, `Update`, `Remove`, `Cancel`, `GetFile`, `SavePDF/SaveXML/SaveHTML`, `SendByMail` |
| `api.Clients` | CRUD (`Create`, `Retrieve`, `List`, `Update`, `Remove`) y `Search(consulta)` |
| `api.Products` | CRUD y `Search(consulta)` |
| `api.BranchOffices` | CRUD |
| `api.Series` | `Create`, `List(sucursal)`, `Retrieve(sucursal, serie)`, `Update`, `Remove(sucursal, serie)` |
| `api.Profile` | `Retrieve()` |
| `api.TaxEntities` | `Retrieve`, `Update`, `UploadImage` (logo), `UploadCsd` |
| `api.Catalogs` | `Units`, `ProductsOrServices`, `PostalCodes`, `NameIDs`, `Currencies`, `PaymentForms`, `PaymentMethods`, `CfdiUses`, `FiscalRegimens`, `CfdiTypes`, `RelationTypes`, `Countries`, `Banks`, `OriginSources`, `PaymentFrequencies`, `ContractTypes`, `ExtraHours`, `Incapacities`, `TypesOfJourney`, `OtherPayment`, `Perceptions`, `RegimenTypes`, `PositionRisks` |
| `api.Customer` | `Validate(modelo)` |
| `api.Store` | `Products(tipo)` (`ProductTypeWeb`, `ProductTypeApi`, `ProductTypeContabilidad`) |
| `api.Charges` | `Preview`, `Create`, `List`, `Retrieve`, `SendByMail(id, correo, ChargeDocumentReceipt/Accuse)` |

### API Multiemisor (`facturama.NewMultiemisor`)

| Servicio | Operaciones |
|---|---|
| `m.Cfdis` | `Create` (2.2), `Create3` (3.3), `Create4` (4.0), `Cancel`, `Remove`, `Retrieve`, `ListByKeyword`, `ListFiltered(CfdiLiteFilter)`, `GetFile`, `GetAcuse`, `SavePDF/SaveXML/SaveHTML`, `SendByMail` |
| `m.Csds` | `Create`, `Retrieve`, `List`, `Update`, `UpdateWithID`, `Remove` |
| `m.Catalogs` | El mismo catálogo que `api.Catalogs` |

### Modelos

Los modelos están en el paquete `models` y conservan los nombres de propiedad y de JSON del SDK de .NET. Las clases con el mismo nombre en distintos namespaces llevan prefijo: por ejemplo `models.ResponseCfdi` (respuesta) frente a `models.Cfdi` (petición), o `models.PayrollIssuer` frente a `models.ForeignTradeIssuer`.

- La herencia de clases de .NET se traduce a un struct embebido, cuyos campos se serializan al mismo nivel, igual que las propiedades heredadas. Por ejemplo, `CfdiMulti` (API Multiemisor) hereda de `Cfdi`, `ResponseCsd` de `Csd`, y los catálogos (`CurrencyCatalog`, `ProductOrServiceCatalog`, etc.) de `CatalogViewModel` (`Name`, `Value`):

  ```go
  cfdi := &models.CfdiMulti{
  	Cfdi: models.Cfdi{
  		CfdiType: models.CfdiTypeIngreso,
  		Receiver: &models.Receiver{Rfc: "XAXX010101000"},
  		Items:    []*models.Item{ /* ... */ },
  	},
  	Issuer: &models.Issuer{Rfc: "EKU9003173C9", FiscalRegime: "601"},
  }
  cfdi.Currency = "MXN" // los campos heredados también se usan directamente
  resp, err := m.Cfdis.Create4(cfdi)
  ```

- Los campos opcionales son punteros o slices, y se omiten al serializar (`NullValueHandling.Ignore` de .NET).
- Las fechas `DateTime` se envían sin zona horaria (`datetime.Local`), y `DateTimeOffset` con zona (`datetime.Offset`). Ambos tipos envuelven `time.Time`.
- Los enums de petición se serializan con su valor `EnumMember` (por ejemplo `models.CfdiTypeIngreso` → `"I"`).

## Errores

Cada respuesta HTTP con código 400 o superior devuelve un `*facturama.Error`:

```go
cfdi, err := api.Cfdis.Create3(modelo)
var fe *facturama.Error
if errors.As(err, &fe) {
	fmt.Println(fe.StatusCode, fe.Message, fe.ModelState) // ModelState: errores por campo
}
if errors.Is(err, facturama.ErrTimeout) {
	// la petición excedió el timeout
}
```

## Diferencias con el SDK de .NET

Estas son las diferencias intencionales. Todas las operaciones de .NET están disponibles.

1. **Métodos `*Async`.** Go no los necesita: cada método es bloqueante y puede llamarse en una goroutine. Se omitieron `Create3Async`, `CreateRet2Async` y `SendByMailAsync` (de CFDI y de retenciones).
2. **`ChargeService.Preview` y `Create`.** El SDK de .NET no envía el cargo en el cuerpo de la petición, así que la API no lo recibe. Esta versión sí lo envía.
3. **`SerieService.List(sucursal)`.** El SDK de .NET ignora el parámetro y consulta `serie/`. Esta versión consulta `serie/{sucursal}`, el mismo endpoint que usa `Create`.
4. **Nombres.** Los métodos usan el estilo de Go (`ID`, `PDF`, `XML`). `List2` pasa a `Search`; `TypesOfJourne` pasa a `TypesOfJourney`; `CfdiLiteService.List(...)` se divide en `ListByKeyword` y `ListFiltered`, y `CfdiService.List(...)` en `ListByKeyword`, `ListFiltered` y `List()`.
5. **Parámetros opcionales.** Los argumentos con valor por defecto de C# son argumentos normales en Go. Un valor cero toma el valor por defecto (`InvoiceTypeIssued`, `CfdiStatusActive`, motivo `"02"`, etc.).
6. **Cancelación de otros tipos.** `CancelWithType` permite cancelar CFDIs recibidos o de nómina, como hace el SDK de Ruby.
7. **Tests de integración.** El SDK de .NET incluye pruebas contra el sandbox que requieren credenciales. Aquí las pruebas son offline (ver abajo).

## Pruebas

```bash
go test -race ./...
```

Las pruebas usan un servidor HTTP simulado (`httptest`). Verifican, para cada método, el verbo HTTP, la ruta, la query, la autenticación básica, el `User-Agent`, el cuerpo JSON, el mapeo de errores y el formato de fechas y enums. **No llaman al sandbox real**: para validar contra la API, ejecuta los ejemplos con tus credenciales de sandbox.

## Ejemplos

```bash
export FACTURAMA_USER=usuario
export FACTURAMA_PASSWORD=contraseña
go run ./examples/create_cfdi
go run ./examples/download_and_send <id-cfdi> correo@ejemplo.com
go run ./examples/multiemisor
```

## Estructura

```
facturama.go        API, Multiemisor, opciones de configuración
client.go           transporte HTTP, autenticación, errores
crud.go             operaciones genéricas (CrudService)
services_web.go     clientes, productos, sucursales, series, perfil, entidad fiscal, CSD, catálogos de clientes, tienda, cargos
cfdi.go             CFDI API Web
cfdi_lite.go        CFDI Lite API Multiemisor
retention.go        retenciones
catalogs.go         catálogos SAT
enums.go            FileFormat, InvoiceType, CfdiStatus, ProductType, ChargeDocumentType
models/             modelos generados desde Facturama/Models del SDK de .NET
datetime/           tipos de fecha compatibles con el JSON de Facturama
examples/           programas de ejemplo
```

Los archivos de `models/` se generaron automáticamente a partir del código C#; no los edites a mano.

## Licencia

Apache License 2.0, igual que el SDK original de Facturama. Ver [LICENSE](LICENSE).
