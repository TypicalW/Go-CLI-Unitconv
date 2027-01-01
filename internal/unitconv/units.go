package unitconv

type Unit struct {
	Name     string
	Symbol   string
	Category string
	Factor   float64
}

var Units = map[string]Unit{

	// Length
	"km": {
		Name:     "Kilometre",
		Symbol:   "km",
		Category: "length",
		Factor:   1000,
	},
	"m": {
		Name:     "Metre",
		Symbol:   "m",
		Category: "length",
		Factor:   1,
	},
	"cm": {
		Name:     "Centimetre",
		Symbol:   "cm",
		Category: "length",
		Factor:   0.01,
	},
	"mm": {
		Name:     "Millimetre",
		Symbol:   "mm",
		Category: "length",
		Factor:   0.001,
	},
	"miles": {
		Name:     "Mile",
		Symbol:   "miles",
		Category: "length",
		Factor:   1609.344,
	},
	"ft": {
		Name:     "Foot",
		Symbol:   "ft",
		Category: "length",
		Factor:   0.3048,
	},
	"in": {
		Name:     "Inch",
		Symbol:   "in",
		Category: "length",
		Factor:   0.0254,
	},

	// Mass
	"kg": {
		Name:     "Kilogram",
		Symbol:   "kg",
		Category: "mass",
		Factor:   1,
	},
	"g": {
		Name:     "Gram",
		Symbol:   "g",
		Category: "mass",
		Factor:   0.001,
	},
	"mg": {
		Name:     "Milligram",
		Symbol:   "mg",
		Category: "mass",
		Factor:   0.000001,
	},
	"lb": {
		Name:     "Pound",
		Symbol:   "lb",
		Category: "mass",
		Factor:   0.45359237,
	},
	"oz": {
		Name:     "Ounce",
		Symbol:   "oz",
		Category: "mass",
		Factor:   0.028349523125,
	},
}
