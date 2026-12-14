package main

import (
	"fmt"

	"github.com/gleberphant/go-carregador-tilemap/tilemap"
)

func main() {
	var tm tilemap.TilemapJSON
	err := tm.Load("./map01.tmj")
	if err != nil {
		fmt.Printf("error:", err.Error())
	}
	tm.Print()
}
