package board

import (
	"reflect"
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

func TestGenerateLegalMovesExcludesKingCaptures(t *testing.T) {
	fen := "4k3/8/8/8/8/8/8/4K2R w - - 0 1"
	b, err := FenToBoard(fen)
	if err != nil {
		t.Fatalf("FenToBoard error: %v", err)
	}

	moves := GenerateLegalMoves(&b)
	for _, m := range moves {
		if m.To == 60 {
			t.Fatalf("expected legal move generation to exclude king captures, got move=%v", m)
		}
	}
}

func TestBlackCastlingMovesAndMakeMove(t *testing.T) {
	fen := "r3k2r/8/8/8/8/8/8/R3K2R b KQkq - 0 1"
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
		if m.Flag == Castling && m.From == 60 && m.To == 62 {
			foundK = true
			km = m
		}
		if m.Flag == Castling && m.From == 60 && m.To == 58 {
			foundQ = true
			qm = m
		}
	}
	if !foundK || !foundQ {
		t.Fatalf("expected both black castling moves, got kingside=%v queenside=%v", foundK, foundQ)
	}

	// Apply kingside castling and check rook moved
	b.MakeMove(km)
	if b.Squares[62] != BlackKing {
		t.Errorf("expected black king on g8 (62), got %v", b.Squares[62])
	}
	if b.Squares[61] != BlackRook {
		t.Errorf("expected black rook on f8 (61), got %v", b.Squares[61])
	}

	// Reset and apply queenside
	b, _ = FenToBoard(fen)
	b.MakeMove(qm)
	if b.Squares[58] != BlackKing {
		t.Errorf("expected black king on c8 (58), got %v", b.Squares[58])
	}
	if b.Squares[59] != BlackRook {
		t.Errorf("expected black rook on d8 (59), got %v", b.Squares[59])
	}
}

func TestCastlingRightsUpdates(t *testing.T) {
	// moving rook should clear its side castling right
	b := NewStartPos()
	// ensure initial rights set
	if b.CastlingRights&(1<<0) == 0 || b.CastlingRights&(1<<1) == 0 {
		t.Fatalf("expected initial white castling rights set")
	}

	// move white rook from h1 (7) to g1 (6)
	b.Squares[7] = WhiteRook
	m := Move{From: 7, To: 6, Flag: Quiet}
	b.MakeMove(m)
	if b.CastlingRights&(1<<0) != 0 {
		t.Errorf("expected white kingside castling right cleared after rook move")
	}

	// moving king should clear both white castling rights
	b = NewStartPos()
	m2 := Move{From: 4, To: 5, Flag: Quiet}
	b.MakeMove(m2)
	if b.CastlingRights&(1<<0) != 0 || b.CastlingRights&(1<<1) != 0 {
		t.Errorf("expected both white castling rights cleared after king move")
	}

	// capturing white queenside rook at a1 (0) should clear Q right
	b = NewStartPos()
	// place a black piece at 8 and capture to 0
	b.Squares[8] = BlackQueen
	capMove := Move{From: 8, To: 0, Flag: Capture}
	b.MakeMove(capMove)
	if b.CastlingRights&(1<<1) != 0 {
		t.Errorf("expected white queenside castling right cleared after rook capture")
	}
}

func TestMakeUnmakeMoves(t *testing.T) {
	t.Run("quiet move restores state", func(t *testing.T) {
		b := NewStartPos()
		orig := b

		m := Move{From: PosOf(4, 1), To: PosOf(4, 2), Flag: Quiet}
		u := b.ApplyMove(m)
		b.UnmakeMove(m, u)

		if !reflect.DeepEqual(b, orig) {
			t.Fatalf("board not restored after quiet move\nwant=%+v\ngot =%+v", orig, b)
		}
	})

	t.Run("capture restores state", func(t *testing.T) {
		var b Board
		b.Squares[PosOf(4, 4)] = WhitePawn
		b.Squares[PosOf(3, 4)] = BlackPawn
		b.SideToMove = White
		orig := b

		m := Move{From: PosOf(4, 4), To: PosOf(3, 4), Flag: Capture}
		u := b.ApplyMove(m)
		b.UnmakeMove(m, u)

		if !reflect.DeepEqual(b, orig) {
			t.Fatalf("board not restored after capture\nwant=%+v\ngot =%+v", orig, b)
		}
	})

	t.Run("double pawn push and en-passant restores state", func(t *testing.T) {
		var b Board
		// white pawn on e5, black pawn on d7
		b.Squares[PosOf(4, 4)] = WhitePawn
		b.Squares[PosOf(3, 6)] = BlackPawn
		b.SideToMove = Black
		orig := b

		// black double pawn push d7->d5
		m1 := Move{From: PosOf(3, 6), To: PosOf(3, 4), Flag: DoublePawnPush}
		u1 := b.ApplyMove(m1)

		// white en-passant capture e5xd6
		m2 := Move{From: PosOf(4, 4), To: PosOf(3, 5), Flag: EnPassant}
		u2 := b.ApplyMove(m2)

		// undo in reverse order
		b.UnmakeMove(m2, u2)
		b.UnmakeMove(m1, u1)

		if !reflect.DeepEqual(b, orig) {
			t.Fatalf("board not restored after en-passant sequence\nwant=%+v\ngot =%+v", orig, b)
		}
	})

	t.Run("promotion restores state", func(t *testing.T) {
		var b Board
		b.Squares[PosOf(4, 6)] = WhitePawn // e7
		b.SideToMove = White
		orig := b

		m := Move{From: PosOf(4, 6), To: PosOf(4, 7), Flag: Promotion, Promotion: WhiteQueen}
		u := b.ApplyMove(m)
		b.UnmakeMove(m, u)

		if !reflect.DeepEqual(b, orig) {
			t.Fatalf("board not restored after promotion\nwant=%+v\ngot =%+v", orig, b)
		}
	})

	t.Run("castling restores state", func(t *testing.T) {
		fen := "r3k2r/8/8/8/8/8/8/R3K2R w KQkq - 0 1"
		b, err := FenToBoard(fen)
		if err != nil {
			t.Fatalf("FenToBoard error: %v", err)
		}
		orig := b

		m := Move{From: 4, To: 6, Flag: Castling}
		u := b.ApplyMove(m)
		b.UnmakeMove(m, u)

		if !reflect.DeepEqual(b, orig) {
			t.Fatalf("board not restored after castling\nwant=%+v\ngot =%+v", orig, b)
		}
	})
}
