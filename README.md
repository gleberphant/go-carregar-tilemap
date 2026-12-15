# go-carregador-tilemap

Biblioteca em Go simples e sem dependências externas para carregar mapas e tilesets exportados pelo editor **Tiled** no formato JSON (`.tmj` e `.tsj`).

## Funcionalidades

- Carregamento de mapas Tiled em formato JSON (`.tmj`).
- Carregamento automático de tilesets externos referenciados pelo mapa (`.tsj`).
- Suporte a camadas de tiles (`tilelayer`) e camadas de objetos (`objectgroup`).
- Utilitários de inspeção via terminal (`Print()`).
- Zero dependências externas (usa apenas a biblioteca padrão do Go).

## Instalação

```bash
go get github.com/gleberphant/go-carregador-tilemap
```

## Uso Básico

```go
package main

import (
	"fmt"
	"log"

	tilemap "github.com/gleberphant/go-carregador-tilemap"
)

func main() {
	tm, err := tilemap.NewTilemap("./testdata/map01.tmj")
	if err != nil {
		log.Fatalf("erro ao carregar o mapa: %v", err)
	}

	fmt.Printf("Mapa: %dx%d tiles (%dx%d px)\n", tm.Cols, tm.Rows, tm.Tilewidth, tm.Tileheight)

	// Percorrendo camadas
	for _, layer := range tm.Layer {
		fmt.Printf("Camada: %s (tipo: %s)\n", layer.Name, layer.Type)

		if layer.Type == "tilelayer" {
			fmt.Printf("  Total de tiles: %d\n", len(layer.Data))
		}

		if layer.Type == "objectgroup" {
			for _, obj := range layer.Objects {
				fmt.Printf("  Objeto #%d (%s): pos=(%d, %d) tam=(%dx%d) gid=%d\n",
					obj.Id, obj.Name, obj.X, obj.Y, obj.Width, obj.Height, obj.Gid)
			}
		}
	}

	// Percorrendo tilesets carregados automaticamente
	for _, ts := range tm.Tilesets {
		fmt.Printf("Tileset: %s | FirstGID: %d | Imagem: %s | Tiles: %d\n",
			ts.Json.Name, ts.Firstgid, ts.Json.Image, ts.Json.Tilecount)
	}
}
```

> **Observação:** Os arquivos `.tsj` referenciados no campo `source` do mapa são resolvidos relativamente ao diretório onde o arquivo `.tmj` está localizado.

### Carregando apenas um Tileset (`.tsj`)

```go
var ts tilemap.TilesetJSON
if err := ts.Load("./testdata/mapset.tsj"); err != nil {
	log.Fatal(err)
}
ts.Print()
```

## API Principal

| Símbolo | Descrição |
|---|---|
| `NewTilemap(pathfile string) (*TilemapJSON, error)` | Cria e carrega um mapa `.tmj` juntamente com seus tilesets `.tsj`. |
| `(*TilemapJSON).Load(pathfile string) error` | Lê e faz o parse do arquivo `.tmj` e de todos os tilesets referenciados. |
| `(*TilemapJSON).Print()` | Imprime as camadas, objetos e informações dos tilesets no terminal. |
| `(*TilesetJSON).Load(filepath string) error` | Lê e faz o parse de um arquivo de tileset `.tsj`. |
| `(*TilesetJSON).Print()` | Imprime os metadados do tileset no terminal. |

## Executando os Testes

Para rodar toda a suíte de testes:

```bash
go test -v ./...
```

Para verificar a cobertura de testes:

```bash
go test -cover ./...
```

## Estrutura do Projeto

```text
.
├── testdata/
│   ├── map01.tmj        # Mapa de exemplo exportado do Tiled
│   ├── mapset.tsj       # Tileset 32x32 de exemplo
│   └── mapset64.tsj     # Tileset 64x64 de exemplo
├── funcs.go             # Construtor NewTilemap
├── tilemap.go           # Struct TilemapJSON e métodos Load/Print
├── tilemap_test.go      # Testes unitários e exemplos do Tilemap
├── tileset.go           # Struct TilesetJSON e métodos Load/Print
├── tileset_test.go      # Testes unitários do Tileset
├── go.mod
└── README.md
```