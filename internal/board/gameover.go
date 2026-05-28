package board

// OppositeColor returns the opposite of the given color.
func OppositeColor(c Color) Color {
	if c == White {
		return Black
	}
	if c == Black {
		return White
	}
	return None
}

// IsInCheck returns true if the given color's king is in check.
func IsInCheck(b *Board, color Color) bool {
	kingSq := findKingSquare(b, color)
	if kingSq < 0 {
		return false
	}
	return IsSquareAttacked(b, kingSq, OppositeColor(color))
}

// IsCheckmate returns true if side to move has no legal moves and is in check.
func IsCheckmate(b *Board) bool {
	moves := GenerateLegalMoves(b)
	if len(moves) != 0 {
		return false
	}
	return IsInCheck(b, b.SideToMove)
}

// IsStalemate returns true if side to move has no legal moves and is not in check.
func IsStalemate(b *Board) bool {
	moves := GenerateLegalMoves(b)
	if len(moves) != 0 {
		return false
	}
	return !IsInCheck(b, b.SideToMove)
}

// IsGameOver returns true when the position is a terminal (checkmate or stalemate).
func IsGameOver(b *Board) bool {
	return IsCheckmate(b) || IsStalemate(b)
}
