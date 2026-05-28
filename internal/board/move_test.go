package board

import (
	"testing"
)

func TestCastlingMovesAndMakeMove(t *testing.T) {
	fen := "r3k2r/8/8/8/8/8/8/R3K2R w KQkq - 0 1"
	b, err := FenToBoard(fen)
	if err != nil {
		t.Fatalf("FenToBoard error: %v", err)
	}

	moves := GeneratePseudoLegalMoves(&b)

	foundK := false
	foundQ := false
	var km Move
	var qm Move
	for _, m := range moves {
		if m.Flag == Castling && m.From == 4 && m.To == 6 {
			foundK = true
			km = m
		}
		if m.Flag == Castling && m.From == 4 && m.To == 2 {
			foundQ = true
			qm = m
		}
	}
	if !foundK || !foundQ {
		t.Fatalf("expected both castling moves, got kingside=%v queenside=%v", foundK, foundQ)
	}

	// Apply kingside castling and check rook moved
	b.MakeMove(km)
	if b.Squares[6] != WhiteKing {
		t.Errorf("expected white king on g1 (6), got %v", b.Squares[6])
	}
	if b.Squares[5] != WhiteRook {
		t.Errorf("expected white rook on f1 (5), got %v", b.Squares[5])
	}

	// Reset and apply queenside
	b, _ = FenToBoard(fen)
	b.MakeMove(qm)
	if b.Squares[2] != WhiteKing {
		t.Errorf("expected white king on c1 (2), got %v", b.Squares[2])
	}
	if b.Squares[3] != WhiteRook {
		t.Errorf("expected white rook on d1 (3), got %v", b.Squares[3])
	}
}

func TestEnPassantGeneration(t *testing.T) {
	fen := "8/8/8/4Pp2/8/8/8/8 w - f6 0 2"
	b, err := FenToBoard(fen)
	if err != nil {
		t.Fatalf("FenToBoard error: %v", err)
	}

	moves := GeneratePseudoLegalMoves(&b)
	found := false
	for _, m := range moves {
		if m.Flag == EnPassant {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("expected an en-passant move to be generated")
	}
}

func TestPromotionGeneration(t *testing.T) {
	fen := "8/4P3/8/8/8/8/8/8 w - - 0 1"
	b, err := FenToBoard(fen)
	if err != nil {
		t.Fatalf("FenToBoard error: %v", err)
	}

	moves := GeneratePseudoLegalMoves(&b)
	count := 0
	for _, m := range moves {
		if m.Flag == Promotion || m.Flag == PromotionCapture {
			count++
		}
	}
	if count != 4 {
		t.Fatalf("expected 4 promotion moves, got %d", count)
	}
}
