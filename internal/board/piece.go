package board

func IsWhite(piece Piece) bool {
	return piece >= WhitePawn && piece <= WhiteKing
}

func IsBlack(piece Piece) bool {
	return piece >= BlackPawn && piece <= BlackKing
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

func PosOf(file int, rank int) int {
	return rank*8 + file
}

func ColorOf(piece Piece) Color {
	if IsWhite(piece) {
		return White
	} else if IsBlack(piece) {
		return Black
	}
	return None
}
