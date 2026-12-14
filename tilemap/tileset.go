package tilemap

import (
	"encoding/json"
	"fmt"
	"os"
)

type TilesetJSON struct {
	Columns     int    `json:"columns"`
	Image       string `json:"image"`
	Imageheight int    `json:"imageheight"`
	Imagewidth  int    `json:"imagewidth"`
	Margin      int    `json:"margin"`
	Name        string `json:"name"`
	Spacing     int    `json:"spacing"`
	Tilecount   int    `json:"tilecount"`
	Tileheight  int    `json:"tileheight"`
	Tilewidth   int    `json:"tilewidth"`
	Type        string `json:"type"`
}

func (t *TilesetJSON) Load(filepath string) error {

	var err error
	bytes, err := os.ReadFile(filepath)
	if err != nil {
		return fmt.Errorf("Erro ao carregar arquivo : %w", err)
	}

	err = json.Unmarshal(bytes, &t)
	if err != nil {
		return fmt.Errorf("Erro ao deserializar JSON : %w", err)
	}

	return nil

}

func (t *TilesetJSON) Print() {

	fmt.Printf("\n Textura: %s", t.Image)
	fmt.Printf("\n Tile-height: %d", t.Tileheight)
	fmt.Printf("\n Tile-width: %d", t.Tilewidth)
	fmt.Printf("\n Columns: %d", t.Columns)
	fmt.Printf("\n Total Tiles: %d", t.Tilecount)

	fmt.Println()
}
