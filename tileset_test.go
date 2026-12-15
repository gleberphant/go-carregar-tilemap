package gocarregardortilemap

import (
	"os"
	"path/filepath"
	"testing"
)

func TestTilesetLoad_Success(t *testing.T) {
	tests := []struct {
		name        string
		file        string
		wantName    string
		wantImage   string
		wantCols    int
		wantTileW   int
		wantTileH   int
		wantCount   int
		wantImgW    int
		wantImgH    int
		wantMargin  int
		wantSpacing int
		wantType    string
	}{
		{
			name:        "mapset 32x32",
			file:        filepath.Join("testdata", "mapset.tsj"),
			wantName:    "mapset",
			wantImage:   "images/mapset.png",
			wantCols:    34,
			wantTileW:   32,
			wantTileH:   32,
			wantCount:   816,
			wantImgW:    1088,
			wantImgH:    768,
			wantMargin:  0,
			wantSpacing: 0,
			wantType:    "tileset",
		},
		{
			name:        "mapset 64x64",
			file:        filepath.Join("testdata", "mapset64.tsj"),
			wantName:    "mapset64",
			wantImage:   "images/mapset.png",
			wantCols:    17,
			wantTileW:   64,
			wantTileH:   64,
			wantCount:   204,
			wantImgW:    1088,
			wantImgH:    768,
			wantMargin:  0,
			wantSpacing: 0,
			wantType:    "tileset",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var ts TilesetJSON
			if err := ts.Load(tc.file); err != nil {
				t.Fatalf("TilesetJSON.Load(%q) retornou erro inesperado: %v", tc.file, err)
			}

			if ts.Name != tc.wantName {
				t.Errorf("Name = %q, esperado %q", ts.Name, tc.wantName)
			}
			if ts.Image != tc.wantImage {
				t.Errorf("Image = %q, esperado %q", ts.Image, tc.wantImage)
			}
			if ts.Columns != tc.wantCols {
				t.Errorf("Columns = %d, esperado %d", ts.Columns, tc.wantCols)
			}
			if ts.Tilewidth != tc.wantTileW || ts.Tileheight != tc.wantTileH {
				t.Errorf("Tile size = %dx%d, esperado %dx%d", ts.Tilewidth, ts.Tileheight, tc.wantTileW, tc.wantTileH)
			}
			if ts.Tilecount != tc.wantCount {
				t.Errorf("Tilecount = %d, esperado %d", ts.Tilecount, tc.wantCount)
			}
			if ts.Imagewidth != tc.wantImgW || ts.Imageheight != tc.wantImgH {
				t.Errorf("Image size = %dx%d, esperado %dx%d", ts.Imagewidth, ts.Imageheight, tc.wantImgW, tc.wantImgH)
			}
			if ts.Margin != tc.wantMargin {
				t.Errorf("Margin = %d, esperado %d", ts.Margin, tc.wantMargin)
			}
			if ts.Spacing != tc.wantSpacing {
				t.Errorf("Spacing = %d, esperado %d", ts.Spacing, tc.wantSpacing)
			}
			if ts.Type != tc.wantType {
				t.Errorf("Type = %q, esperado %q", ts.Type, tc.wantType)
			}
		})
	}
}

func TestTilesetLoad_FileNotFound(t *testing.T) {
	var ts TilesetJSON
	err := ts.Load(filepath.Join("testdata", "nao_existe.tsj"))
	if err == nil {
		t.Fatal("esperava erro ao carregar arquivo inexistente, mas obteve nil")
	}
}

func TestTilesetLoad_InvalidJSON(t *testing.T) {
	tmpFile := filepath.Join(t.TempDir(), "invalido.tsj")
	if err := os.WriteFile(tmpFile, []byte(`{json invalido`), 0644); err != nil {
		t.Fatalf("erro ao criar arquivo temporário: %v", err)
	}

	var ts TilesetJSON
	if err := ts.Load(tmpFile); err == nil {
		t.Fatal("esperava erro ao deserializar JSON inválido, mas obteve nil")
	}
}

func TestTilesetPrint(t *testing.T) {
	var ts TilesetJSON
	if err := ts.Load(filepath.Join("testdata", "mapset.tsj")); err != nil {
		t.Fatalf("erro ao carregar tileset: %v", err)
	}

	// Garante que Print executa sem panic
	ts.Print()
}
