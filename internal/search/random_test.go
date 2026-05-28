package search

import (
	"testing"

	"github.com/edhlii/amadeus-chess-engine/internal/board"
)

func TestRandomLegalMoveReturnsLegalMove(t *testing.T) {
	b := board.NewStartPos()

	move, ok := RandomLegalMove(&b)
	if !ok {
		t.Fatalf("expected a legal move from the start position")
	}

	legalMoves := board.GenerateLegalMoves(&b)
	found := false
	for _, legalMove := range legalMoves {
		if legalMove == move {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("random move was not legal: %+v", move)
	}
}

func TestRandomLegalMoveReturnsFalseWhenNoMovesExist(t *testing.T) {
	var b board.Board

	_, ok := RandomLegalMove(&b)
	if ok {
		t.Fatalf("expected no move when the board has no legal moves")
	}
}

func TestMakeRandomMoveAppliesMove(t *testing.T) {
	b := board.NewStartPos()
	originalSide := b.SideToMove

	move, ok := MakeRandomMove(&b)
	if !ok {
		t.Fatalf("expected a move to be made")
	}

	if b.SideToMove == originalSide {
		t.Fatalf("expected side to move to change after making a move")
	}

	if b.Squares[move.To] == board.Empty {
		t.Fatalf("expected moved piece to appear on destination square")
	}
}
