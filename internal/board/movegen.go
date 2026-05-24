package board

func GeneratePseudoLegalMoves(b *Board) []Move {
	moves := make([]Move, 0, 64)
	for sq, piece := range b.Squares {
		if piece == Empty {
			continue
		}

		// TODO:
		// if piece belong to side to move
		// generate moves depending on piece type.

		_ = sq
	}
	return moves
}
