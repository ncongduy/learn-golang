package iteration

import "testing"

// Adapted from "Learn Go with Tests" by Chris James (MIT license).

func TestRepeat(t *testing.T) {
	t.Run("five a", func(t *testing.T) {
		assertRepeated(t, Repeat("a", 5), "aaaaa")
	})
	t.Run("three go", func(t *testing.T) {
		assertRepeated(t, Repeat("go", 3), "gogogo")
	})
	t.Run("zero", func(t *testing.T) {
		assertRepeated(t, Repeat("z", 0), "")
	})
}

func assertRepeated(t testing.TB, got, want string) {
	t.Helper()
	if got != want {
		t.Errorf("got %q want %q", got, want)
	}
}
