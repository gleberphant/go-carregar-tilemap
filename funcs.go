package gocarregardortilemap

import "fmt"

func NewTilemap(pathfile string) (*TilemapJSON, error) {
	var tm TilemapJSON

	if err := tm.Load(pathfile); err != nil {
		return nil, fmt.Errorf("Erro ao carregar %s: %w", pathfile, err)
	}

	return &tm, nil

}
