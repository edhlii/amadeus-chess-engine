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

func TestBestMoveAtDepthAvoidsRepeatedPositions(t *testing.T) {
	b := board.Board{
		SideToMove: board.White,
		EnPassant:  -1,
		Fullmove:   1,
	}
	b.Squares[board.PosOf(4, 0)] = board.WhiteKing
	b.Squares[board.PosOf(1, 0)] = board.WhiteKnight
	b.Squares[board.PosOf(4, 7)] = board.BlackKing

	repeatingMove := board.NewMove(board.PosOf(1, 0), board.PosOf(0, 2))

	repetition := map[board.PositionKey]int{
		b.PositionKey(): 1,
	}

	undo := b.ApplyMove(repeatingMove)
	repetition[b.PositionKey()] = 2
	b.UnmakeMove(repeatingMove, undo)

	move, ok := BestMoveAtDepthWithHistory(&b, 1, repetition)
	if !ok {
		t.Fatalf("expected a legal move")
	}

	if move == repeatingMove {
		t.Fatalf("expected search to avoid the repeated move, got %+v", move)
	}

	if move == (board.Move{}) {
		t.Fatalf("expected a concrete move, got zero value")
	}
}
