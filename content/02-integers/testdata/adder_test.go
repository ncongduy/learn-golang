package integers

import (
	"fmt"
	"testing"
)

// Adapted from "Learn Go with Tests" by Chris James (MIT license).

func TestAdder(t *testing.T) {
	t.Run("two plus two", func(t *testing.T) {
		assertSum(t, Add(2, 2), 4)
	})
	t.Run("negatives", func(t *testing.T) {
		assertSum(t, Add(-1, -2), -3)
	})
	t.Run("bigger numbers", func(t *testing.T) {
		assertSum(t, Add(1000, 337), 1337)
	})
}

func assertSum(t testing.TB, got, want int) {
	t.Helper()
	if got != want {
		t.Errorf("got %d want %d", got, want)
	}
}

func ExampleAdd() {
	sum := Add(1, 5)
	fmt.Println(sum)
	// Output: 6
}
