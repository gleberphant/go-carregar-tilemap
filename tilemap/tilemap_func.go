package tilemap

import (
	"encoding/json"
	"fmt"
	"os"
)

func (t *TilemapJSON) Load(filepath string) error {

	bytes, err := os.ReadFile(filepath)
	if err != nil {
		return fmt.Errorf("Error ao ler aqruivo %s: %s", filepath, err.Error())
	}

	err = json.Unmarshal(bytes, &t)

	if err != nil {
		return fmt.Errorf("Error ao ler aqruivo %s: %s", filepath, err.Error())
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
}
