package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestCSVToJSON(t *testing.T) {
	csv := "nome,idade,ativo\nAna,30,true\nBruno,25,false\n"
	var out bytes.Buffer
	if err := CSVToJSON(strings.NewReader(csv), &out, false); err != nil {
		t.Fatal(err)
	}
	got := out.String()
	// idade vira número e ativo vira booleano (coerção de tipos)
	if !strings.Contains(got, `"idade":30`) {
		t.Errorf("esperava idade numérica, saída: %s", got)
	}
	if !strings.Contains(got, `"ativo":true`) {
		t.Errorf("esperava booleano, saída: %s", got)
	}
	if !strings.Contains(got, `"nome":"Ana"`) {
		t.Errorf("esperava nome string, saída: %s", got)
	}
}

func TestJSONToCSV(t *testing.T) {
	json := `[{"nome":"Ana","idade":30},{"nome":"Bruno","idade":25}]`
	var out bytes.Buffer
	if err := JSONToCSV(strings.NewReader(json), &out); err != nil {
		t.Fatal(err)
	}
	got := out.String()
	// cabeçalho determinístico (ordenado): idade,nome
	if !strings.HasPrefix(got, "idade,nome\n") {
		t.Errorf("cabeçalho inesperado: %q", got)
	}
	if !strings.Contains(got, "30,Ana") || !strings.Contains(got, "25,Bruno") {
		t.Errorf("linhas inesperadas: %q", got)
	}
}

func TestRoundTrip(t *testing.T) {
	original := "idade,nome\n30,Ana\n25,Bruno\n"
	var asJSON, backToCSV bytes.Buffer
	if err := CSVToJSON(strings.NewReader(original), &asJSON, false); err != nil {
		t.Fatal(err)
	}
	if err := JSONToCSV(&asJSON, &backToCSV); err != nil {
		t.Fatal(err)
	}
	if backToCSV.String() != original {
		t.Errorf("ida-e-volta divergiu:\norig: %q\ngot:  %q", original, backToCSV.String())
	}
}

func TestEmptyCSV(t *testing.T) {
	var out bytes.Buffer
	if err := CSVToJSON(strings.NewReader(""), &out, false); err != nil {
		t.Fatal(err)
	}
	if strings.TrimSpace(out.String()) != "[]" {
		t.Errorf("CSV vazio deveria virar [], veio %q", out.String())
	}
}

func TestNestedValueBecomesJSONCell(t *testing.T) {
	json := `[{"nome":"Ana","tags":["go","cli"]}]`
	var out bytes.Buffer
	if err := JSONToCSV(strings.NewReader(json), &out); err != nil {
		t.Fatal(err)
	}
	// O array vira JSON na célula; o CSV escapa as aspas internas duplicando-as.
	if !strings.Contains(out.String(), `"[""go"",""cli""]"`) {
		t.Errorf("array aninhado deveria virar JSON (escapado) na célula: %q", out.String())
	}
}

func TestRunDetectsDirectionFromFlag(t *testing.T) {
	var out, errBuf bytes.Buffer
	in := strings.NewReader("a,b\n1,2\n")
	if err := run([]string{"-to", "json"}, in, &out, &errBuf); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), `"a":1`) {
		t.Errorf("saída inesperada: %s", out.String())
	}
}
