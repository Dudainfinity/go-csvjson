<div align="center">
  <h1>csvjson</h1>
  <p><strong>Conversor CSV ⇄ JSON em Go — um binário único, sem dependências em runtime.</strong></p>
</div>

<div align="center">
  <img src="docs/demo.png" alt="csvjson em uso no terminal" width="680" />
</div>

---

## Visão geral

`csvjson` é uma ferramenta de linha de comando que converte **CSV para JSON** e
**JSON para CSV**. É o tipo de utilitário em que Go brilha: compila para um único
executável estático, sem runtime nem dependências externas — basta copiar o binário.

Construído **só com a biblioteca padrão** (`encoding/csv`, `encoding/json`, `flag`).

## Destaques

- **Conversão nos dois sentidos**, com direção detectada pela extensão ou via `-to`
- **Coerção de tipos**: na ida para JSON, `349` vira número e `true` vira booleano
- **Lê de arquivo ou de stdin**, escreve em arquivo ou stdout (compõe com pipes Unix)
- **Saída determinística**: cabeçalho do CSV sempre na mesma ordem
- **Valores aninhados** (arrays/objetos) viram JSON dentro da célula do CSV
- **Funções testáveis** que operam sobre `io.Reader`/`io.Writer`

## Instalação

```bash
git clone https://github.com/Dudainfinity/go-csvjson.git
cd go-csvjson
go build -o csvjson .
```

Ou rode direto: `go run . -to json < dados.csv`

## Uso

```bash
# CSV -> JSON (detecta pela extensão dos arquivos)
csvjson -in dados.csv -out dados.json

# JSON -> CSV
csvjson -in dados.json -out dados.csv

# Via pipe, com JSON indentado
cat dados.csv | csvjson -to json -pretty

# Forçando a direção
csvjson -to csv < dados.json
```

### Flags

| Flag       | Descrição                                          |
|------------|----------------------------------------------------|
| `-in`      | Arquivo de entrada (padrão: stdin)                 |
| `-out`     | Arquivo de saída (padrão: stdout)                  |
| `-to`      | Direção: `json` ou `csv` (padrão: pela extensão)   |
| `-pretty`  | Indenta o JSON de saída                            |

## Testes

```bash
go test ./...
```

Cobre as duas conversões, a coerção de tipos, a ida-e-volta (CSV → JSON → CSV idêntico),
CSV vazio e valores aninhados.

## Stack

- **Go 1.22**, apenas biblioteca padrão (zero dependências de terceiros)

---

Desenvolvido por [Dudainfinity](https://github.com/Dudainfinity).
