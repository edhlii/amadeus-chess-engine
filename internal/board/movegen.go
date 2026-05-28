package board

func GeneratePseudoLegalMoves(b *Board) []Move {
	moves := make([]Move, 0, 64)

	for sq, piece := range b.Squares {
		if piece == Empty {
			continue
		}

		if b.SideToMove == White && ColorOf(piece) == Black {
			continue
		}

		if b.SideToMove == Black && ColorOf(piece) == White {
			continue
		}

		switch piece {
		case WhitePawn, BlackPawn:
			GeneratePawnMoves(b, sq, &moves)
		case WhiteKnight, BlackKnight:
			GenerateKnightMoves(b, sq, &moves)
		case WhiteBishop, BlackBishop:
			GenerateBishopMoves(b, sq, &moves)
		case WhiteRook, BlackRook:
			GenerateRookMoves(b, sq, &moves)
		case WhiteQueen, BlackQueen:
			GenerateQueenMoves(b, sq, &moves)
		case WhiteKing, BlackKing:
			GenerateKingMoves(b, sq, &moves)
		}
	}

	return moves
}
