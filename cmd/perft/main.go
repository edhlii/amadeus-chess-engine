package main

import (
	"testing"

	"github.com/edhlii/amadeus-chess-engine/internal/board"
)

func TestFenStartPosition(t *testing.T) {
	fen := "rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1"

	b, err := board.FenToBoard(fen)
	if err != nil {
		t.Fatal(err)
	}

	if b.Squares[0] != board.WhiteRook {
		t.Fatalf("expected a1 to be WhiteRook")
	}

	if b.Squares[4] != board.WhiteKing {
		t.Fatalf("expected e1 to be WhiteKing")
	}

	if b.Squares[60] != board.BlackKing {
		t.Fatalf("expected e8 to be BlackKing")
	}

	if b.SideToMove != board.White {
		t.Fatalf("expected white to move")
	}

	if b.CastlingRights != 0b1111 {
		t.Fatalf("expected all castling rights")
	}

	board.PrintBoard(b)
}

func main() {
	t := &testing.T{}
	TestFenStartPosition(t)
}
