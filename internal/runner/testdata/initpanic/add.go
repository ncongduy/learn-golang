package fixture

var table = build()

func build() []int {
	var t []int
	return t[:3] // panics while the package initialises, before any test
}

func Add(a, b int) int { return a + b + len(table) }
