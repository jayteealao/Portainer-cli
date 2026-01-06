package output

import (
	"encoding/json"
	"io"
	"net/http"

	"gopkg.in/yaml.v3"
)

type Formatter struct {
	format string
}

// New creates a new formatter for the given format.
func New(format string) *Formatter {
	return &Formatter{format: format}
}

// FormatObject writes arbitrary data according to the selected format.
func (f *Formatter) FormatObject(w io.Writer, data any) error {
	switch f.format {
	case "json":
		enc := json.NewEncoder(w)
		enc.SetIndent("", "  ")
		return enc.Encode(data)
	case "yaml":
		out, err := yaml.Marshal(data)
		if err != nil {
			return err
		}
		_, err = w.Write(out)
		return err
	default:
		enc := json.NewEncoder(w)
		enc.SetIndent("", "  ")
		return enc.Encode(data)
	}
}

// FormatResponse writes the response body according to format.
func (f *Formatter) FormatResponse(w io.Writer, resp *http.Response) error {
	switch f.format {
	case "json":
		var data any
		if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
			return err
		}
		enc := json.NewEncoder(w)
		enc.SetIndent("", "  ")
		return enc.Encode(data)
	case "yaml":
		var data any
		if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
			return err
		}
		out, err := yaml.Marshal(data)
		if err != nil {
			return err
		}
		_, err = w.Write(out)
		return err
	case "raw":
		_, err := io.Copy(w, resp.Body)
		return err
	default:
		_, err := io.Copy(w, resp.Body)
		return err
	}
}
