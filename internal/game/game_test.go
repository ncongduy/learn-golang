package game

import (
	"testing"

	"github.com/ncongduy/learn-golang/content"
	"github.com/ncongduy/learn-golang/internal/progress"
)

func TestCheckPredict(t *testing.T) {
	l := content.Level{Type: "predict", Choices: []string{"1", "2"}, Answer: "2"}
	if !Check(l, Attempt{Choice: "2"}) {
		t.Error("right choice rejected")
	}
	if Check(l, Attempt{Choice: "1"}) {
		t.Error("wrong choice accepted")
	}
}

func TestCheckOrder(t *testing.T) {
	l := content.Level{Type: "order", Lines: []string{"\tif ok {", "\t\tf()", "\t}", "\t}"}}
	if !Check(l, Attempt{Lines: []string{"\tif ok {", "\t\tf()", "\t}", "\t}"}}) {
		t.Error("right order rejected")
	}
	if Check(l, Attempt{Lines: []string{"\t\tf()", "\tif ok {", "\t}", "\t}"}}) {
		t.Error("swapped order accepted")
	}
	// The two "}" lines are interchangeable: lines are compared by text.
	swappedBraces := []string{"\tif ok {", "\t\tf()", l.Lines[3], l.Lines[2]}
	if !Check(l, Attempt{Lines: swappedBraces}) {
		t.Error("identical lines in swapped positions rejected")
	}
	if Check(l, Attempt{Lines: []string{"\tif ok {", "\t\tf()", "\t}"}}) {
		t.Error("too few lines accepted")
	}
}

func TestCheckSpotBug(t *testing.T) {
	l := content.Level{Type: "spot-bug", BugLine: 6}
	if !Check(l, Attempt{Line: 6}) {
		t.Error("bug line rejected")
	}
	if Check(l, Attempt{Line: 5}) {
		t.Error("wrong line accepted")
	}
}

func TestCheckFillBlank(t *testing.T) {
	l := content.Level{Type: "fill-blank", Answers: [][]string{{"int"}, {"+"}}}
	if !Check(l, Attempt{Gaps: []string{"  int ", "+"}}) {
		t.Error("answer with surrounding spaces rejected")
	}
	l = content.Level{Type: "fill-blank", Answers: [][]string{{"int", "int64"}}}
	if !Check(l, Attempt{Gaps: []string{"int64"}}) {
		t.Error("second variant rejected")
	}
	if Check(l, Attempt{Gaps: []string{"Int"}}) {
		t.Error("wrong case accepted")
	}
	if Check(l, Attempt{Gaps: []string{"int", "int"}}) {
		t.Error("wrong gap count accepted")
	}
}

func TestStars(t *testing.T) {
	for wrong, want := range map[int]int{0: 3, 1: 2, 2: 1, 7: 1} {
		if got := Stars(wrong); got != want {
			t.Errorf("Stars(%d) = %d, want %d", wrong, got, want)
		}
	}
}

func book() content.Book {
	ch := func(id string) content.Chapter {
		return content.Chapter{ID: id, Levels: make([]content.Level, 3)}
	}
	return content.Book{Chapters: []content.Chapter{ch("01"), ch("02")}}
}

func TestLevelKey(t *testing.T) {
	if got := LevelKey("01-hello", 2); got != "01-hello/2" {
		t.Errorf("LevelKey = %q", got)
	}
}

func TestUnlockFresh(t *testing.T) {
	u := Unlock(book(), progress.New())
	want := map[string]bool{"01": true, "02": false}
	for id, open := range want {
		if u.Lands[id] != open {
			t.Errorf("land %s open = %v, want %v", id, u.Lands[id], open)
		}
	}
	if !u.Levels["01/1"] || u.Levels["01/2"] || u.Levels["02/1"] {
		t.Errorf("levels = %v, want only 01/1 open", u.Levels)
	}
	if u.Bosses["01"] {
		t.Error("boss 01 open before its levels are solved")
	}
	if _, listed := u.Levels["02/3"]; !listed {
		t.Error("closed levels must be listed as false")
	}
}

func TestUnlockBossAfterAllLevels(t *testing.T) {
	p := progress.New()
	p.SetStars("01/1", 1)
	p.SetStars("01/2", 3)
	if u := Unlock(book(), p); u.Bosses["01"] || !u.Levels["01/3"] {
		t.Errorf("after 2 levels: boss open = %v, level 3 open = %v", u.Bosses["01"], u.Levels["01/3"])
	}
	p.SetStars("01/3", 2)
	if u := Unlock(book(), p); !u.Bosses["01"] || u.Lands["02"] {
		t.Errorf("after 3 levels: boss open = %v, land 2 open = %v", u.Bosses["01"], u.Lands["02"])
	}
}

func TestUnlockNextLandAfterBoss(t *testing.T) {
	p := progress.New()
	for n := 1; n <= 3; n++ {
		p.SetStars(LevelKey("01", n), 3)
	}
	p.Defeat("01")
	u := Unlock(book(), p)
	if !u.Lands["02"] || !u.Levels["02/1"] || u.Levels["02/2"] {
		t.Errorf("land 2 = %v, 02/1 = %v, 02/2 = %v", u.Lands["02"], u.Levels["02/1"], u.Levels["02/2"])
	}
}

func TestTotalStars(t *testing.T) {
	p := progress.New()
	p.SetStars("01/1", 3)
	p.SetStars("01/2", 2)
	if got := TotalStars(p); got != 5 {
		t.Errorf("TotalStars = %d, want 5", got)
	}
}
