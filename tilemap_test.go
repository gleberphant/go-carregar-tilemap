package gocarregardortilemap

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestNewTilemap_Success(t *testing.T) {
	path := filepath.Join("testdata", "map01.tmj")

	tm, err := NewTilemap(path)
	if err != nil {
		t.Fatalf("NewTilemap(%q) retornou erro inesperado: %v", path, err)
	}
	if tm == nil {
		t.Fatal("NewTilemap retornou ponteiro nil sem erro")
	}

	// Dimensões gerais do mapa
	if tm.Cols != 60 || tm.Rows != 30 {
		t.Errorf("dimensões do mapa = %dx%d, esperado 60x30", tm.Cols, tm.Rows)
	}
	if tm.Tilewidth != 32 || tm.Tileheight != 32 {
		t.Errorf("tamanho do tile = %dx%d, esperado 32x32", tm.Tilewidth, tm.Tileheight)
	}

	// Camadas (3 tilelayers + 1 objectgroup)
	if len(tm.Layer) != 4 {
		t.Fatalf("len(Layer) = %d, esperado 4", len(tm.Layer))
	}

	expectedLayers := []struct {
		name string
		typ  string
	}{
		{"floor", "tilelayer"},
		{"decor", "tilelayer"},
		{"walls", "tilelayer"},
		{"objects", "objectgroup"},
	}

	for i, want := range expectedLayers {
		got := tm.Layer[i]
		if got.Name != want.name {
			t.Errorf("Layer[%d].Name = %q, esperado %q", i, got.Name, want.name)
		}
		if got.Type != want.typ {
			t.Errorf("Layer[%d].Type = %q, esperado %q", i, got.Type, want.typ)
		}
	}

	// Verifica dados da primeira tilelayer ("floor")
	floor := tm.Layer[0]
	if floor.Width != 60 || floor.Height != 30 {
		t.Errorf("floor size = %dx%d, esperado 60x30", floor.Width, floor.Height)
	}
	if len(floor.Data) != 60*30 {
		t.Fatalf("len(floor.Data) = %d, esperado %d", len(floor.Data), 60*30)
	}
	if floor.Data[0] != 149 {
		t.Errorf("floor.Data[0] = %d, esperado 149", floor.Data[0])
	}
	if floor.Data[len(floor.Data)-1] != 150 {
		t.Errorf("último tile de floor = %d, esperado 150", floor.Data[len(floor.Data)-1])
	}

	// Verifica camada de objetos ("objects")
	objLayer := tm.Layer[3]
	if len(objLayer.Objects) != 3 {
		t.Fatalf("len(objects) = %d, esperado 3", len(objLayer.Objects))
	}

	firstObj := objLayer.Objects[0]
	if firstObj.Id != 13 || firstObj.Gid != 944 || firstObj.Name != "point" {
		t.Errorf("Objects[0] = {Id:%d Gid:%d Name:%q}, esperado {Id:13 Gid:944 Name:\"point\"}",
			firstObj.Id, firstObj.Gid, firstObj.Name)
	}
	if firstObj.X != 731 || firstObj.Y != 304 || firstObj.Width != 64 || firstObj.Height != 64 {
		t.Errorf("Objects[0] bounds = (x:%d y:%d w:%d h:%d), esperado (731, 304, 64, 64)",
			firstObj.X, firstObj.Y, firstObj.Width, firstObj.Height)
	}

	// Verifica tilesets carregados automaticamente
	if len(tm.Tilesets) != 2 {
		t.Fatalf("len(Tilesets) = %d, esperado 2", len(tm.Tilesets))
	}

	ts0 := tm.Tilesets[0]
	if ts0.Firstgid != 1 || ts0.Source != "mapset.tsj" || ts0.Json.Name != "mapset" || ts0.Json.Tilecount != 816 {
		t.Errorf("Tilesets[0] inesperado: Firstgid=%d Source=%q Json.Name=%q Tilecount=%d",
			ts0.Firstgid, ts0.Source, ts0.Json.Name, ts0.Json.Tilecount)
	}

	ts1 := tm.Tilesets[1]
	if ts1.Firstgid != 817 || ts1.Source != "mapset64.tsj" || ts1.Json.Name != "mapset64" || ts1.Json.Tilecount != 204 {
		t.Errorf("Tilesets[1] inesperado: Firstgid=%d Source=%q Json.Name=%q Tilecount=%d",
			ts1.Firstgid, ts1.Source, ts1.Json.Name, ts1.Json.Tilecount)
	}
}

func TestNewTilemap_FileNotFound(t *testing.T) {
	tm, err := NewTilemap(filepath.Join("testdata", "mapa_inexistente.tmj"))
	if err == nil {
		t.Fatal("esperava erro ao carregar mapa inexistente, mas obteve nil")
	}
	if tm != nil {
		t.Errorf("esperava Tilemap nil em caso de erro, mas obteve %+v", tm)
	}
}

func TestTilemapLoad_InvalidJSON(t *testing.T) {
	tmpFile := filepath.Join(t.TempDir(), "invalido.tmj")
	if err := os.WriteFile(tmpFile, []byte(`{"layers": [`), 0644); err != nil {
		t.Fatalf("erro ao criar arquivo temporário: %v", err)
	}

	var tm TilemapJSON
	if err := tm.Load(tmpFile); err == nil {
		t.Fatal("esperava erro ao deserializar JSON inválido, mas obteve nil")
	}
}

func TestTilemapLoad_MissingTileset(t *testing.T) {
	tmpFile := filepath.Join(t.TempDir(), "mapa_sem_tileset.tmj")
	content := `{
		"width": 2,
		"height": 2,
		"tilewidth": 32,
		"tileheight": 32,
		"layers": [],
		"tilesets": [
			{"firstgid": 1, "source": "tileset_inexistente.tsj"}
		]
	}`
	if err := os.WriteFile(tmpFile, []byte(content), 0644); err != nil {
		t.Fatalf("erro ao criar arquivo temporário: %v", err)
	}

	var tm TilemapJSON
	if err := tm.Load(tmpFile); err == nil {
		t.Fatal("esperava erro quando o arquivo .tsj referenciado não existe, mas obteve nil")
	}
}

func TestTilemapPrint(t *testing.T) {
	tm, err := NewTilemap(filepath.Join("testdata", "map01.tmj"))
	if err != nil {
		t.Fatalf("erro ao carregar mapa: %v", err)
	}

	// Garante que Print executa sem panic
	tm.Print()
}

func ExampleNewTilemap() {
	tm, err := NewTilemap(filepath.Join("testdata", "map01.tmj"))
	if err != nil {
		panic(err)
	}

	fmt.Printf("Mapa: %dx%d (%dpx x %dpx)\n", tm.Cols, tm.Rows, tm.Tilewidth, tm.Tileheight)
	fmt.Printf("Camadas: %d | Tilesets: %d\n", len(tm.Layer), len(tm.Tilesets))
	// Output:
	// Mapa: 60x30 (32px x 32px)
	// Camadas: 4 | Tilesets: 2
}
