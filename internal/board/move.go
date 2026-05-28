package board

type MoveFlag uint8

const (
	Quiet MoveFlag = iota
	DoublePawnPush
	Capture
	Promotion
	PromotionCapture
	EnPassant
	Castling
)

type Move struct {
	From      int
	To        int
	Promotion Piece
	Flag      MoveFlag
}

func NewMove(from, to int) Move {
	return Move{
		From: from,
		To:   to,
		Flag: Quiet,
	}
}

type MoveUndo struct {
	From               int
	To                 int
	Moved              Piece // original piece on From
	Captured           Piece // original piece on To (or captured en-passant pawn)
	Promotion          Piece
	Flag               MoveFlag
	PrevCastlingRights uint8
	PrevEnPassant      int
	PrevHalfmoveClock  int
	PrevFullmove       int
	PrevSide           Color
	// Castling rook movement
	RookFrom int
	RookTo   int
	// For en-passant captured square
	EnPassantCapturedSquare int
}

// ApplyMove performs the move and returns a MoveUndo that can be passed to UnmakeMove
func (b *Board) ApplyMove(m Move) MoveUndo {
	u := MoveUndo{
		From:                    m.From,
		To:                      m.To,
		Promotion:               m.Promotion,
		Flag:                    m.Flag,
		PrevCastlingRights:      b.CastlingRights,
		PrevEnPassant:           b.EnPassant,
		PrevHalfmoveClock:       b.HalfmoveClock,
		PrevFullmove:            b.Fullmove,
		PrevSide:                b.SideToMove,
		RookFrom:                -1,
		RookTo:                  -1,
		EnPassantCapturedSquare: -1,
	}

	fromPiece := b.Squares[m.From]
	u.Moved = fromPiece

	// capture default
	captured := b.Squares[m.To]
	u.Captured = captured

	// Update halfmove clock
	if fromPiece == WhitePawn || fromPiece == BlackPawn || m.Flag == Capture || m.Flag == EnPassant || m.Flag == Promotion || m.Flag == PromotionCapture {
		b.HalfmoveClock = 0
	} else {
		b.HalfmoveClock++
	}

	// Clear en-passant by default
	b.EnPassant = -1

	// En-passant capture handling
	if m.Flag == EnPassant {
		if fromPiece == WhitePawn {
			capSq := m.To - 8
			if capSq >= 0 && capSq < 64 {
				u.EnPassantCapturedSquare = capSq
				u.Captured = b.Squares[capSq]
				b.Squares[capSq] = Empty
			}
		} else if fromPiece == BlackPawn {
			capSq := m.To + 8
			if capSq >= 0 && capSq < 64 {
				u.EnPassantCapturedSquare = capSq
				u.Captured = b.Squares[capSq]
				b.Squares[capSq] = Empty
			}
		}
	}

	// Castling
	if m.Flag == Castling {
		// move king
		b.Squares[m.To] = fromPiece
		b.Squares[m.From] = Empty

		if fromPiece == WhiteKing {
			if m.To == 6 { // white kingside
				b.Squares[5] = b.Squares[7]
				u.RookFrom = 7
				u.RookTo = 5
				b.Squares[7] = Empty
			} else if m.To == 2 { // white queenside
				b.Squares[3] = b.Squares[0]
				u.RookFrom = 0
				u.RookTo = 3
				b.Squares[0] = Empty
			}
			b.CastlingRights &^= (1<<0 | 1<<1)
		} else if fromPiece == BlackKing {
			if m.To == 62 { // black kingside
				b.Squares[61] = b.Squares[63]
				u.RookFrom = 63
				u.RookTo = 61
				b.Squares[63] = Empty
			} else if m.To == 58 { // black queenside
				b.Squares[59] = b.Squares[56]
				u.RookFrom = 56
				u.RookTo = 59
				b.Squares[56] = Empty
			}
			b.CastlingRights &^= (1<<2 | 1<<3)
		}

		// flip side and fullmove
		if b.SideToMove == Black {
			b.Fullmove++
		}
		if b.SideToMove == White {
			b.SideToMove = Black
		} else {
			b.SideToMove = White
		}

		return u
	}

	// Promotions
	if m.Flag == Promotion || m.Flag == PromotionCapture {
		b.Squares[m.To] = m.Promotion
		b.Squares[m.From] = Empty
	} else {
		// normal move
		b.Squares[m.To] = fromPiece
		b.Squares[m.From] = Empty
	}

	// If a rook was captured, clear corresponding castling rights
	if captured == WhiteRook {
		if m.To == 0 {
			b.CastlingRights &^= 1 << 1
		} else if m.To == 7 {
			b.CastlingRights &^= 1 << 0
		}
	} else if captured == BlackRook {
		if m.To == 56 {
			b.CastlingRights &^= 1 << 3
		} else if m.To == 63 {
			b.CastlingRights &^= 1 << 2
		}
	}

	// If a rook moved, clear its side castling right
	if fromPiece == WhiteRook {
		if m.From == 0 {
			b.CastlingRights &^= 1 << 1
		} else if m.From == 7 {
			b.CastlingRights &^= 1 << 0
		}
	} else if fromPiece == BlackRook {
		if m.From == 56 {
			b.CastlingRights &^= 1 << 3
		} else if m.From == 63 {
			b.CastlingRights &^= 1 << 2
		}
	}

	// If king moved, clear both castling rights for that color
	if fromPiece == WhiteKing {
		b.CastlingRights &^= (1<<0 | 1<<1)
	} else if fromPiece == BlackKing {
		b.CastlingRights &^= (1<<2 | 1<<3)
	}

	// Double pawn push sets en-passant target
	if m.Flag == DoublePawnPush {
		if fromPiece == WhitePawn {
			b.EnPassant = m.From + 8
		} else if fromPiece == BlackPawn {
			b.EnPassant = m.From - 8
		}
	}

	// flip side and update fullmove
	if b.SideToMove == Black {
		b.Fullmove++
	}
	if b.SideToMove == White {
		b.SideToMove = Black
	} else {
		b.SideToMove = White
	}

	return u
}

// MakeMove applies the given move to the board, updating squares, side to move,
// castling rights, en-passant square, and move clocks. It handles captures,
// en-passant, promotions, double pawn push (sets en-passant), and castling (moves rook).
func (b *Board) MakeMove(m Move) {
	// Use ApplyMove which returns undo information; keep MakeMove behavior
	_ = b.ApplyMove(m)
}

// UnmakeMove reverts a previously applied move using the provided MoveUndo
func (b *Board) UnmakeMove(m Move, u MoveUndo) {
	// restore side, fullmove, halfmove, castling rights, en-passant
	b.SideToMove = u.PrevSide
	b.Fullmove = u.PrevFullmove
	b.HalfmoveClock = u.PrevHalfmoveClock
	b.CastlingRights = u.PrevCastlingRights
	b.EnPassant = u.PrevEnPassant

	// revert squares according to move type
	if u.Flag == Castling {
		// move king back
		b.Squares[u.From] = u.Moved
		b.Squares[u.To] = u.Captured
		// move rook back
		if u.RookFrom >= 0 && u.RookTo >= 0 {
			b.Squares[u.RookFrom] = b.Squares[u.RookTo]
			b.Squares[u.RookTo] = Empty
		}
		return
	}

	if u.Flag == EnPassant {
		// moving pawn back
		b.Squares[u.From] = u.Moved
		// remove pawn from landing square
		b.Squares[u.To] = Empty
		// restore captured pawn
		if u.EnPassantCapturedSquare >= 0 {
			b.Squares[u.EnPassantCapturedSquare] = u.Captured
		}
		return
	}

	if u.Flag == Promotion || u.Flag == PromotionCapture {
		// restore pawn to from
		b.Squares[u.From] = u.Moved
		// restore captured piece (could be empty)
		b.Squares[u.To] = u.Captured
		return
	}

	// normal move or capture
	b.Squares[u.From] = u.Moved
	b.Squares[u.To] = u.Captured
}
