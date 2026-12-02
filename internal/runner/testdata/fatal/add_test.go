package fixture

import "testing"

func TestAdd(t *testing.T) {
	t.Run("one", func(t *testing.T) {
		if got := Add(1, 0); got != 1 {
			t.Errorf("got %d want 1", got)
		}
	})
	t.Run("two", func(t *testing.T) {
		if got := Add(1, 1); got != 2 {
			t.Errorf("got %d want 2", got)
		}
	})
}

func TestLater(t *testing.T) {}
