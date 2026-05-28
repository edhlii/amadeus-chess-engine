package board

// MakeMove applies the given move to the board, updating squares, side to move,
// castling rights, en-passant square, and move clocks. It handles captures,
// en-passant, promotions, double pawn push (sets en-passant), and castling (moves rook).
func (b *Board) MakeMove(m Move) {
	fromPiece := b.Squares[m.From]
	toPiece := b.Squares[m.To]

	// Update halfmove clock: reset on pawn move or any capture or promotion
	if fromPiece == WhitePawn || fromPiece == BlackPawn || m.Flag == Capture || m.Flag == EnPassant || m.Flag == Promotion || m.Flag == PromotionCapture {
		b.HalfmoveClock = 0
	} else {
		b.HalfmoveClock++
	}

	// Clear en-passant by default
	b.EnPassant = -1

	// Handle en-passant capture removal
	if m.Flag == EnPassant {
		if fromPiece == WhitePawn {
			captured := m.To - 8
			if captured >= 0 && captured < 64 {
				b.Squares[captured] = Empty
			}
		} else if fromPiece == BlackPawn {
			captured := m.To + 8
			if captured >= 0 && captured < 64 {
				b.Squares[captured] = Empty
			}
		}
	}

	// Handle castling: move king and rook, clear castling rights for that color
	if m.Flag == Castling {
		b.Squares[m.To] = fromPiece
		b.Squares[m.From] = Empty

		if fromPiece == WhiteKing {
			// White kingside
			if m.To == 6 {
				b.Squares[5] = b.Squares[7]
				b.Squares[7] = Empty
			} else if m.To == 2 { // White queenside
				b.Squares[3] = b.Squares[0]
				b.Squares[0] = Empty
			}
			// clear white castling bits
			b.CastlingRights &^= (1<<0 | 1<<1)
		} else if fromPiece == BlackKing {
			// Black kingside
			if m.To == 62 {
				b.Squares[61] = b.Squares[63]
				b.Squares[63] = Empty
			} else if m.To == 58 { // Black queenside
				b.Squares[59] = b.Squares[56]
				b.Squares[56] = Empty
			}
			// clear black castling bits
			b.CastlingRights &^= (1<<2 | 1<<3)
		}

		// Flip side and update fullmove
		oldSide := b.SideToMove
		if oldSide == Black {
			b.Fullmove++
		}
		if b.SideToMove == White {
			b.SideToMove = Black
		} else {
			b.SideToMove = White
		}
		return
	}

	// Handle promotions
	if m.Flag == Promotion || m.Flag == PromotionCapture {
		b.Squares[m.To] = m.Promotion
		b.Squares[m.From] = Empty
	} else {
		// Normal move or capture
		b.Squares[m.To] = fromPiece
		b.Squares[m.From] = Empty
	}

	// If a rook was captured, clear corresponding castling rights
	if toPiece == WhiteRook {
		if m.To == 0 {
			b.CastlingRights &^= 1 << 1 // clear white Q
		} else if m.To == 7 {
			b.CastlingRights &^= 1 << 0 // clear white K
		}
	} else if toPiece == BlackRook {
		if m.To == 56 {
			b.CastlingRights &^= 1 << 3 // clear black q
		} else if m.To == 63 {
			b.CastlingRights &^= 1 << 2 // clear black k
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

	// Flip side and update fullmove
	oldSide := b.SideToMove
	if oldSide == Black {
		b.Fullmove++
	}
	if b.SideToMove == White {
		b.SideToMove = Black
	} else {
		b.SideToMove = White
	}
}
