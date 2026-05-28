package board

// IsSquareAttacked returns true if the given square is attacked by the given color.
func IsSquareAttacked(b *Board, sq int, by Color) bool {
	if by == None {
		return false
	}

	f := FileOf(sq)
	r := RankOf(sq)

	// Pawn attacks
	if by == White {
		// white pawn attackers are at sq-7 (from left) and sq-9 (from right)
		if IsInBoard(f-1, r-1) {
			if b.Squares[PosOf(f-1, r-1)] == WhitePawn {
				return true
			}
		}
		if IsInBoard(f+1, r-1) {
			if b.Squares[PosOf(f+1, r-1)] == WhitePawn {
				return true
			}
		}
	} else {
		// black pawn attackers are at sq-7 (from right) and sq-9 (from left) relative to black
		if IsInBoard(f-1, r+1) {
			if b.Squares[PosOf(f-1, r+1)] == BlackPawn {
				return true
			}
		}
		if IsInBoard(f+1, r+1) {
			if b.Squares[PosOf(f+1, r+1)] == BlackPawn {
				return true
			}
		}
	}

	// Knight attacks
	knightFileOffsets := [8]int{1, 2, 2, 1, -1, -2, -2, -1}
	knightRankOffsets := [8]int{2, 1, -1, -2, -2, -1, 1, 2}
	for i := 0; i < 8; i++ {
		tf := f + knightFileOffsets[i]
		tr := r + knightRankOffsets[i]
		if !IsInBoard(tf, tr) {
			continue
		}
		p := b.Squares[PosOf(tf, tr)]
		if by == White {
			if p == WhiteKnight {
				return true
			}
		} else {
			if p == BlackKnight {
				return true
			}
		}
	}

	// Sliding pieces: rook/queen (orthogonal)
	orthFiles := [4]int{1, -1, 0, 0}
	orthRanks := [4]int{0, 0, 1, -1}
	for d := 0; d < 4; d++ {
		tf := f + orthFiles[d]
		tr := r + orthRanks[d]
		for IsInBoard(tf, tr) {
			p := b.Squares[PosOf(tf, tr)]
			if p != Empty {
				if ColorOf(p) == by {
					if p == WhiteRook || p == BlackRook || p == WhiteQueen || p == BlackQueen {
						// ensure piece matches attacker color
						if (by == White && (p == WhiteRook || p == WhiteQueen)) || (by == Black && (p == BlackRook || p == BlackQueen)) {
							return true
						}
					}
				}
				break
			}
			tf += orthFiles[d]
			tr += orthRanks[d]
		}
	}

	// Sliding pieces: bishop/queen (diagonal)
	diagFiles := [4]int{1, 1, -1, -1}
	diagRanks := [4]int{1, -1, 1, -1}
	for d := 0; d < 4; d++ {
		tf := f + diagFiles[d]
		tr := r + diagRanks[d]
		for IsInBoard(tf, tr) {
			p := b.Squares[PosOf(tf, tr)]
			if p != Empty {
				if ColorOf(p) == by {
					if p == WhiteBishop || p == BlackBishop || p == WhiteQueen || p == BlackQueen {
						if (by == White && (p == WhiteBishop || p == WhiteQueen)) || (by == Black && (p == BlackBishop || p == BlackQueen)) {
							return true
						}
					}
				}
				break
			}
			tf += diagFiles[d]
			tr += diagRanks[d]
		}
	}

	// King adjacency
	kingFileOffsets := [8]int{1, 1, 0, -1, -1, -1, 0, 1}
	kingRankOffsets := [8]int{0, 1, 1, 1, 0, -1, -1, -1}
	for i := 0; i < 8; i++ {
		tf := f + kingFileOffsets[i]
		tr := r + kingRankOffsets[i]
		if !IsInBoard(tf, tr) {
			continue
		}
		p := b.Squares[PosOf(tf, tr)]
		if by == White {
			if p == WhiteKing {
				return true
			}
		} else {
			if p == BlackKing {
				return true
			}
		}
	}

	return false
}
