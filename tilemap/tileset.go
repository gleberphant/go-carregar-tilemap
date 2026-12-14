package tilemap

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
