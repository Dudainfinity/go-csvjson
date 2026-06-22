package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
)

func main() {
	if err := run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, "erro:", err)
		os.Exit(1)
	}
}

func run(args []string, stdin io.Reader, stdout, stderr io.Writer) error {
	fs := flag.NewFlagSet("csvjson", flag.ContinueOnError)
	fs.SetOutput(stderr)
	var (
		input  = fs.String("in", "", "arquivo de entrada (padrão: stdin)")
		output = fs.String("out", "", "arquivo de saída (padrão: stdout)")
		to     = fs.String("to", "", "direção: json ou csv (padrão: detecta pela extensão)")
		pretty = fs.Bool("pretty", false, "indenta o JSON de saída")
	)
	fs.Usage = func() {
		fmt.Fprintln(stderr, "csvjson — conversor CSV <-> JSON")
		fmt.Fprintln(stderr, "\nUso:")
		fmt.Fprintln(stderr, "  csvjson -in dados.csv -out dados.json")
		fmt.Fprintln(stderr, "  cat dados.csv | csvjson -to json -pretty")
		fmt.Fprintln(stderr, "\nFlags:")
		fs.PrintDefaults()
	}
	if err := fs.Parse(args); err != nil {
		return err
	}

	direction, err := resolveDirection(*to, *input, *output)
	if err != nil {
		return err
	}

	in, closeIn, err := openInput(*input, stdin)
	if err != nil {
		return err
	}
	defer closeIn()

	out, closeOut, err := openOutput(*output, stdout)
	if err != nil {
		return err
	}
	defer closeOut()

	switch direction {
	case "json":
		return CSVToJSON(in, out, *pretty)
	case "csv":
		return JSONToCSV(in, out)
	default:
		return fmt.Errorf("direção inválida: %q (use json ou csv)", direction)
	}
}

// resolveDirection decide se a conversão é para json ou csv. A flag -to tem
// prioridade; senão, deduz pela extensão do arquivo de saída ou de entrada.
func resolveDirection(to, input, output string) (string, error) {
	if to != "" {
		return strings.ToLower(to), nil
	}
	if ext := extOf(output); ext != "" {
		return ext, nil // saída .json -> json; .csv -> csv
	}
	switch extOf(input) {
	case "csv":
		return "json", nil // entrada CSV -> saída JSON
	case "json":
		return "csv", nil
	}
	return "", fmt.Errorf("não foi possível detectar a direção; use -to json|csv")
}

func extOf(path string) string {
	switch {
	case strings.HasSuffix(strings.ToLower(path), ".json"):
		return "json"
	case strings.HasSuffix(strings.ToLower(path), ".csv"):
		return "csv"
	}
	return ""
}

func openInput(path string, stdin io.Reader) (io.Reader, func(), error) {
	if path == "" {
		return stdin, func() {}, nil
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, nil, err
	}
	return f, func() { f.Close() }, nil
}

func openOutput(path string, stdout io.Writer) (io.Writer, func(), error) {
	if path == "" {
		return stdout, func() {}, nil
	}
	f, err := os.Create(path)
	if err != nil {
		return nil, nil, err
	}
	return f, func() { f.Close() }, nil
}
