package facturama

import (
	"encoding/base64"
	"fmt"
	"net/url"
	"os"
	"strconv"
)

// saveBase64File decodes a base64 document returned by the API and writes it to path.
func saveBase64File(path, content string) error {
	data, err := base64.StdEncoding.DecodeString(content)
	if err != nil {
		return fmt.Errorf("facturama: decoding file content: %w", err)
	}
	return os.WriteFile(path, data, 0o644)
}

// optInt formats an optional integer query value; nil becomes an empty string.
func optInt(v *int) string {
	if v == nil {
		return ""
	}
	return strconv.Itoa(*v)
}

// path returns the lowercase format name used in the URLs (xml, pdf, html).
func (f FileFormat) path() string {
	return string(f)
}

// catalogQuery builds the "keyword" query used by the catalog search endpoints.
func catalogQuery(keyword string) url.Values {
	return url.Values{"keyword": {keyword}}
}
