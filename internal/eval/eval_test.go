package eval

import (
	"testing"

	"github.com/edhlii/amadeus-chess-engine/internal/board"
)

func TestEvaluate_StartPos(t *testing.T) {
	b := board.NewStartPos()
	v := Evaluate(&b)
	if v != 0 {
		t.Fatalf("expected 0 for starting position, got %d", v)
	}
}

func TestEvaluate_MaterialAdvantage(t *testing.T) {
	// White has an extra pawn on e2
	fen := "8/8/8/8/8/8/4P3/8 w - - 0 1"
	b, err := board.FenToBoard(fen)
	if err != nil {
		t.Fatalf("FenToBoard error: %v", err)
	}
	v := Evaluate(&b)
	if v <= 0 {
		t.Fatalf("expected positive score for extra white pawn, got %d", v)
	}
}

func TestEvaluate_BlackMaterialAdvantage(t *testing.T) {
	// Black has an extra knight
	fen := "8/8/8/8/8/8/8/2n5 b - - 0 1"
	b, err := board.FenToBoard(fen)
	if err != nil {
		t.Fatalf("FenToBoard error: %v", err)
	}
	v := Evaluate(&b)
	if v >= 0 {
		t.Fatalf("expected negative score for extra black knight, got %d", v)
	}
}

func TestEvaluate_PSTKnightCentralization(t *testing.T) {
	centerFen := "8/8/8/3N4/8/8/8/8 w - - 0 1"
	rimFen := "8/8/8/8/8/8/8/N7 w - - 0 1"

	centerBoard, err := board.FenToBoard(centerFen)
	if err != nil {
		t.Fatalf("FenToBoard error (center): %v", err)
	}

	rimBoard, err := board.FenToBoard(rimFen)
	if err != nil {
		t.Fatalf("FenToBoard error (rim): %v", err)
	}

	centerScore := Evaluate(&centerBoard)
	rimScore := Evaluate(&rimBoard)

	if centerScore <= rimScore {
		t.Fatalf("expected centralized knight score (%d) > rim knight score (%d)", centerScore, rimScore)
	}
}
