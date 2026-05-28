package board

import (
	"testing"
)

func TestKingGenerationAdjacency(t *testing.T) {
	var b Board
	from := PosOf(4, 3) // e4
	b.Squares[from] = WhiteKing
	b.SideToMove = White

	moves := make([]Move, 0)
	GenerateKingMoves(&b, from, &moves)

	if len(moves) != 8 {
		t.Fatalf("expected 8 king moves from center, got %d: %v", len(moves), moves)
	}
}

func TestKnightGenerationCenter(t *testing.T) {
	var b Board
	from := PosOf(4, 3) // e4
	b.Squares[from] = WhiteKnight
	b.SideToMove = White

	moves := make([]Move, 0)
	GenerateKnightMoves(&b, from, &moves)

	if len(moves) != 8 {
		t.Fatalf("expected 8 knight moves from center, got %d: %v", len(moves), moves)
	}
}

func TestPawnGenerationBasic(t *testing.T) {
	var b Board
	b.EnPassant = -1
	// place white pawn on e2 (file 4, rank 1)
	from := PosOf(4, 1)
	b.Squares[from] = WhitePawn
	b.SideToMove = White

	moves := make([]Move, 0)
	GeneratePawnMoves(&b, from, &moves)

	foundOne := false
	foundTwo := false
	for _, m := range moves {
		if m.To == PosOf(4, 2) && m.Flag == Quiet {
			foundOne = true
		}
		if m.To == PosOf(4, 3) && m.Flag == DoublePawnPush {
			foundTwo = true
		}
	}
	if !foundOne || !foundTwo {
		t.Fatalf("expected single and double pawn pushes, got moves=%v", moves)
	}
}

func TestPieceHelpers(t *testing.T) {
	if !IsWhite(WhitePawn) {
		t.Fatalf("expected WhitePawn to be white")
	}
	if !IsBlack(BlackKnight) {
		t.Fatalf("expected BlackKnight to be black")
	}
	if ColorOf(Empty) != None {
		t.Fatalf("expected ColorOf(Empty) == None")
	}

	sq := PosOf(3, 5)
	if FileOf(sq) != 3 {
		t.Fatalf("FileOf mismatch: got %d", FileOf(sq))
	}
	if RankOf(sq) != 5 {
		t.Fatalf("RankOf mismatch: got %d", RankOf(sq))
	}

	if !IsInBoard(0, 0) || IsInBoard(-1, 0) || IsInBoard(8, 0) {
		t.Fatalf("IsInBoard boundary checks failed")
	}
}

func TestRookBishopQueenGenerationCenter(t *testing.T) {
	var b Board
	from := PosOf(3, 3) // d4
	b.Squares[from] = WhiteRook
	b.SideToMove = White
	moves := make([]Move, 0)
	GenerateRookMoves(&b, from, &moves)
	if len(moves) != 14 {
		t.Fatalf("expected 14 rook moves from center, got %d: %v", len(moves), moves)
	}

	moves = moves[:0]
	b.Squares[from] = WhiteBishop
	GenerateBishopMoves(&b, from, &moves)
	if len(moves) != 13 {
		t.Fatalf("expected 13 bishop moves from center, got %d: %v", len(moves), moves)
	}

	moves = moves[:0]
	b.Squares[from] = WhiteQueen
	GenerateQueenMoves(&b, from, &moves)
	if len(moves) != 27 {
		t.Fatalf("expected 27 queen moves from center, got %d: %v", len(moves), moves)
	}
}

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
