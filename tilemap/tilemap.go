package tilemap

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

type TilemapJSON struct {
	Layer []struct {
		Name   string `json:"name"`
		Width  int    `json:"width"`
		Height int    `json:"height"`
		Type   string `json:"type"`
		Data   []int  `json:"data,omitempty"`

		Objects []struct {
			Gid    int    `json:"gid"`
			Id     int    `json:"id"`
			Name   string `json:"name"`
			Type   string `json:"type"`
			X      int    `json:"x"`
			Y      int    `json:"y"`
			Width  int    `json:"width"`
			Height int    `json:"height"`
		} `json:"objects,omitempty"`
	} `json:"layers"`

	Tilesets []struct {
		Firstgid int    `json:"firstgid"`
		Source   string `json:"source"`
		Json     TilesetJSON
	} `json:"tilesets"`

	Tileheight int `json:"tileheight"`
	Tilewidth  int `json:"tilewidth"`
	Cols       int `json:"width"`
	Rows       int `json:"height"`
}

func NewTilemap(pathfile string) (*TilemapJSON, error) {
	var tm TilemapJSON

	if err := tm.Load(pathfile); err != nil {
		return nil, fmt.Errorf("Erro ao carregar %s: %w", pathfile, err)
	}

	return &tm, nil

}

func (t *TilemapJSON) Load(pathfile string) error {

	bytes, err := os.ReadFile(pathfile)
	if err != nil {
		return fmt.Errorf("Error ao ler aqruivo %s: %s", pathfile, err.Error())
	}

	err = json.Unmarshal(bytes, &t)

	if err != nil {
		return fmt.Errorf("Error ao ler arquivo %s: %s", pathfile, err.Error())
	}

	dir := filepath.Dir(pathfile)

	for i := range t.Tilesets {

		tilesetFile := "./" + dir + "/" + t.Tilesets[i].Source

		if err := t.Tilesets[i].Json.Load(tilesetFile); err != nil {
			return fmt.Errorf("Error ao ler arquivo %s: %s", tilesetFile, err.Error())
		}

	}

	return nil

}

func (t *TilemapJSON) Print() {

	for _, v := range t.Layer {
		fmt.Println()
		fmt.Printf("Layer: %s ", v.Name)
		fmt.Println()

		if v.Data != nil {
			for i, d := range v.Data {
				if i%v.Width == 0 {
					fmt.Println()
				}
				fmt.Printf("%03d ", d)
			}
		} else {

			for i, d := range v.Objects {

				fmt.Println()
				fmt.Printf("%02d : %v", i, d)
			}
		}

		fmt.Println()

	}
	for _, v := range t.Tilesets {
		fmt.Printf("\n Tileset: %s", v.Source)
		v.Json.Print()
	}

}
