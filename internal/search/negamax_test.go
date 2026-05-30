package search

import (
	"testing"
	"time"

	"github.com/edhlii/amadeus-chess-engine/internal/board"
)

func TestNegamaxReturnsMateScoreForCheckmatedSide(t *testing.T) {
	fen := "7k/6Q1/5K2/8/8/8/8/8 b - - 0 1"
	b, err := board.FenToBoard(fen)
	if err != nil {
		t.Fatalf("FenToBoard error: %v", err)
	}

	score, ok := negamax(&b, 1, 0, -mateScore, mateScore, time.Time{}, nil)
	if !ok {
		t.Fatalf("expected negamax to complete on a terminal position")
	}

	expected := -mateScore
	if score != expected {
		t.Fatalf("expected mate score %d, got %d", expected, score)
	}
}
