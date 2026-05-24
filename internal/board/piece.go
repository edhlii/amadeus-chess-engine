package board

func IsWhite(piece Piece) bool {
	return piece >= WhitePawn && piece <= WhiteKing
}

func IsEnemy(piece Piece, color Color) bool {
	if piece == Empty {
		return false
	}
	if color == White {
		return !IsWhite(piece)
	}
	return IsWhite(piece)
}

func FileOf(sq int) int {
	return sq % 8
}

func RankOf(sq int) int {
	return sq / 8
}
