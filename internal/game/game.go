// Package game holds the rules: checking answers, awarding stars and
// deciding what is unlocked.
package game

import (
	"fmt"
	"slices"
	"strings"

	"github.com/ncongduy/learn-golang/content"
	"github.com/ncongduy/learn-golang/internal/progress"
)

// Attempt is a player's answer to a puzzle. Which field is used depends on
// the level's type.
type Attempt struct {
	Choice string   `json:"choice,omitempty"` // predict
	Lines  []string `json:"lines,omitempty"`  // order
	Line   int      `json:"line,omitempty"`   // spot-bug, 1-based
	Gaps   []string `json:"gaps,omitempty"`   // fill-blank
}

// Check reports whether the attempt solves the level.
func Check(l content.Level, a Attempt) bool {
	switch l.Type {
	case "predict":
		return a.Choice == l.Answer
	case "order":
		// Compared by text, so identical lines are interchangeable.
		return slices.Equal(a.Lines, l.Lines)
	case "spot-bug":
		return a.Line == l.BugLine
	case "fill-blank":
		if len(a.Gaps) != len(l.Answers) {
			return false
		}
		for i, g := range a.Gaps {
			if !slices.Contains(l.Answers[i], strings.TrimSpace(g)) {
				return false
			}
		}
		return true
	}
	return false
}

// Stars is the reward for solving a level after wrongBefore wrong checks.
func Stars(wrongBefore int) int {
	return max(3-wrongBefore, 1)
}

// LevelKey names level n (1-based) of a chapter in the progress file.
func LevelKey(chapterID string, n int) string {
	return fmt.Sprintf("%s/%d", chapterID, n)
}

// Unlocks lists every land, level and boss with whether it is open.
type Unlocks struct {
	Lands  map[string]bool `json:"lands"`
	Levels map[string]bool `json:"levels"`
	Bosses map[string]bool `json:"bosses"`
}

// Unlock applies the unlock rules: a land opens when the previous land's
// boss is defeated, levels open in order, and the boss opens once every
// level has at least one star.
func Unlock(b content.Book, p progress.Progress) Unlocks {
	u := Unlocks{Lands: map[string]bool{}, Levels: map[string]bool{}, Bosses: map[string]bool{}}
	for i, ch := range b.Chapters {
		open := i == 0 || p.Bosses[b.Chapters[i-1].ID]
		u.Lands[ch.ID] = open
		allSolved := true
		for n := 1; n <= len(ch.Levels); n++ {
			u.Levels[LevelKey(ch.ID, n)] = open && (n == 1 || p.Levels[LevelKey(ch.ID, n-1)] > 0)
			if p.Levels[LevelKey(ch.ID, n)] == 0 {
				allSolved = false
			}
		}
		u.Bosses[ch.ID] = open && allSolved
	}
	return u
}

// TotalStars adds up the best stars of every level.
func TotalStars(p progress.Progress) int {
	total := 0
	for _, s := range p.Levels {
		total += s
	}
	return total
}
