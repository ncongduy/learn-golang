package fixture

import "log"

func Add(a, b int) int {
	if b == 1 {
		log.Fatal("giving up") // ends the whole test binary mid-test
	}
	return a + b
}
