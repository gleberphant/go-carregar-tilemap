package main

import (
	"fmt"

	"github.com/gleberphant/go-carregador-tilemap/tilemap"
)

func main() {
	var tm tilemap.TilemapJSON
	err := tm.Load("./mapas/map01.tmj")
	if err != nil {
		fmt.Printf("error:", err.Error())
	}
	tm.Print()

	var ts tilemap.TilesetJSON
	err = ts.Load("./mapas/" + tm.Tilesets[0].Source)
	if err != nil {
		fmt.Printf("error:", err.Error())
	}
	ts.Print()

}
