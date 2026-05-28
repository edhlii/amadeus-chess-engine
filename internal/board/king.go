package board

func GenerateKingMoves(b *Board, from int, moves *[]Move) {
	piece := b.Squares[from]
	if piece == Empty {
		return
	}

	file := FileOf(from)
	rank := RankOf(from)
	color := ColorOf(piece)

	fileOffsets := [8]int{1, 1, 0, -1, -1, -1, 0, 1}
	rankOffsets := [8]int{0, 1, 1, 1, 0, -1, -1, -1}

	for i := 0; i < 8; i++ {
		tf := file + fileOffsets[i]
		tr := rank + rankOffsets[i]
		if IsInBoard(tf, tr) {
			target := PosOf(tf, tr)
			if b.Squares[target] == Empty {
				*moves = append(*moves, Move{
					From: from,
					To:   target,
					Flag: Quiet,
				})
			} else if IsEnemy(b.Squares[target], color) {
				*moves = append(*moves, Move{
					From: from,
					To:   target,
					Flag: Capture,
				})
			}

			// Castling
			// Castling rights bits: 0 = K, 1 = Q, 2 = k, 3 = q
			color := ColorOf(piece)
			if color == White {
				// White kingside K
				if b.CastlingRights&(1<<0) != 0 {
					// squares f1 (5) and g1 (6) must be empty
					if b.Squares[5] == Empty && b.Squares[6] == Empty {
						// king not in check and passing squares not attacked
						if !IsSquareAttacked(b, from, Black) && !IsSquareAttacked(b, 5, Black) && !IsSquareAttacked(b, 6, Black) {
							// rook must be on h1
							if b.Squares[7] == WhiteRook {
								*moves = append(*moves, Move{From: from, To: 6, Flag: Castling})
							}
						}
					}
				}
				// White queenside Q
				if b.CastlingRights&(1<<1) != 0 {
					// squares d1 (3), c1 (2), b1 (1) must be empty
					if b.Squares[3] == Empty && b.Squares[2] == Empty && b.Squares[1] == Empty {
						if !IsSquareAttacked(b, from, Black) && !IsSquareAttacked(b, 3, Black) && !IsSquareAttacked(b, 2, Black) {
							if b.Squares[0] == WhiteRook {
								*moves = append(*moves, Move{From: from, To: 2, Flag: Castling})
							}
						}
					}
				}
			} else if color == Black {
				// Black kingside k
				if b.CastlingRights&(1<<2) != 0 {
					// f8 (61) g8 (62)
					if b.Squares[61] == Empty && b.Squares[62] == Empty {
						if !IsSquareAttacked(b, from, White) && !IsSquareAttacked(b, 61, White) && !IsSquareAttacked(b, 62, White) {
							if b.Squares[63] == BlackRook {
								*moves = append(*moves, Move{From: from, To: 62, Flag: Castling})
							}
						}
					}
				}
				// Black queenside q
				if b.CastlingRights&(1<<3) != 0 {
					// d8 (59), c8 (58), b8 (57)
					if b.Squares[59] == Empty && b.Squares[58] == Empty && b.Squares[57] == Empty {
						if !IsSquareAttacked(b, from, White) && !IsSquareAttacked(b, 59, White) && !IsSquareAttacked(b, 58, White) {
							if b.Squares[56] == BlackRook {
								*moves = append(*moves, Move{From: from, To: 58, Flag: Castling})
							}
						}
					}
				}
			}
		}
	}
}
