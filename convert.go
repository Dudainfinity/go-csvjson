// Package main implementa um conversor CSV <-> JSON usando apenas a biblioteca
// padrão de Go. As funções de conversão operam sobre io.Reader/io.Writer, o que
// as torna fáceis de testar e de encadear (arquivo, stdin, buffer...).
package main

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"sort"
	"strconv"
)

// CSVToJSON lê um CSV (primeira linha = cabeçalho) e escreve um array JSON de
// objetos. Cada célula vira uma string; números e booleanos são convertidos
// para os tipos JSON correspondentes para um resultado mais natural.
func CSVToJSON(r io.Reader, w io.Writer, pretty bool) error {
	reader := csv.NewReader(r)
	reader.FieldsPerRecord = -1 // tolera linhas com nº de campos diferente

	header, err := reader.Read()
	if err == io.EOF {
		return writeJSON(w, []any{}, pretty)
	}
	if err != nil {
		return fmt.Errorf("lendo cabeçalho: %w", err)
	}

	records := make([]map[string]any, 0)
	for {
		row, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return fmt.Errorf("lendo linha: %w", err)
		}
		obj := make(map[string]any, len(header))
		for i, col := range header {
			if i < len(row) {
				obj[col] = coerce(row[i])
			} else {
				obj[col] = ""
			}
		}
		records = append(records, obj)
	}
	return writeJSON(w, records, pretty)
}

// JSONToCSV lê um array JSON de objetos e escreve um CSV. O cabeçalho é a união
// das chaves, na ordem de primeira aparição (saída determinística).
func JSONToCSV(r io.Reader, w io.Writer) error {
	var rows []map[string]any
	if err := json.NewDecoder(r).Decode(&rows); err != nil {
		return fmt.Errorf("decodificando JSON (esperado um array de objetos): %w", err)
	}

	headers := collectHeaders(rows)
	writer := csv.NewWriter(w)
	defer writer.Flush()

	if err := writer.Write(headers); err != nil {
		return err
	}
	for _, row := range rows {
		record := make([]string, len(headers))
		for i, h := range headers {
			record[i] = stringify(row[h])
		}
		if err := writer.Write(record); err != nil {
			return err
		}
	}
	return writer.Error()
}

// collectHeaders devolve as chaves na ordem em que aparecem pela primeira vez.
func collectHeaders(rows []map[string]any) []string {
	seen := make(map[string]bool)
	var headers []string
	for _, row := range rows {
		for key := range row {
			if !seen[key] {
				seen[key] = true
				headers = append(headers, key)
			}
		}
	}
	// json decodifica objetos em map (sem ordem garantida); ordenamos
	// alfabeticamente para que a saída seja sempre determinística.
	sort.Strings(headers)
	return headers
}

// coerce tenta interpretar uma string de CSV como número ou booleano.
func coerce(s string) any {
	if s == "" {
		return ""
	}
	if i, err := strconv.ParseInt(s, 10, 64); err == nil {
		return i
	}
	if f, err := strconv.ParseFloat(s, 64); err == nil {
		return f
	}
	if b, err := strconv.ParseBool(s); err == nil && (s == "true" || s == "false") {
		return b
	}
	return s
}

// stringify converte um valor JSON em texto para a célula do CSV.
func stringify(v any) string {
	switch t := v.(type) {
	case nil:
		return ""
	case string:
		return t
	case float64:
		// json decodifica todo número como float64; imprime inteiros sem ".0"
		if t == float64(int64(t)) {
			return strconv.FormatInt(int64(t), 10)
		}
		return strconv.FormatFloat(t, 'f', -1, 64)
	case bool:
		return strconv.FormatBool(t)
	default:
		b, _ := json.Marshal(t) // objetos/arrays aninhados viram JSON na célula
		return string(b)
	}
}

func writeJSON(w io.Writer, v any, pretty bool) error {
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	if pretty {
		enc.SetIndent("", "  ")
	}
	return enc.Encode(v)
}
