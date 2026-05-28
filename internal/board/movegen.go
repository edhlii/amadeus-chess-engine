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

func findKingSquare(b *Board, color Color) int {
	for sq, piece := range b.Squares {
		if color == White && piece == WhiteKing {
			return sq
		}
		if color == Black && piece == BlackKing {
			return sq
		}
	}

	return -1
}

func GenerateLegalMoves(b *Board) []Move {
	pseudoLegalMoves := GeneratePseudoLegalMoves(b)
	legalMoves := make([]Move, 0, len(pseudoLegalMoves))

	for _, move := range pseudoLegalMoves {
		targetPiece := b.Squares[move.To]
		if targetPiece == WhiteKing || targetPiece == BlackKing {
			continue
		}

		undo := b.ApplyMove(move)
		kingSquare := findKingSquare(b, undo.PrevSide)
		if kingSquare >= 0 && !IsSquareAttacked(b, kingSquare, b.SideToMove) {
			legalMoves = append(legalMoves, move)
		}
		b.UnmakeMove(move, undo)
	}

	return legalMoves
}

func GenerateLegalMove(b *Board) []Move {
	return GenerateLegalMoves(b)
}
