package eval

import "github.com/edhlii/amadeus-chess-engine/internal/board"

// Evaluate returns a simple material-based evaluation in centipawns.
// Positive means advantage for White, negative for Black.
func Evaluate(b *board.Board) int {
	score := 0

	for sq, p := range b.Squares {
		switch p {
		case board.WhitePawn:
			score += 100
			// small bonus for advanced pawns
			score += board.RankOf(sq) * 10
		case board.WhiteKnight:
			score += 320
		case board.WhiteBishop:
			score += 330
		case board.WhiteRook:
			score += 500
		case board.WhiteQueen:
			score += 900
		case board.WhiteKing:
			score += 20000

		case board.BlackPawn:
			score -= 100
			// small penalty for advanced black pawns (from White perspective)
			score -= (7 - board.RankOf(sq)) * 10
		case board.BlackKnight:
			score -= 320
		case board.BlackBishop:
			score -= 330
		case board.BlackRook:
			score -= 500
		case board.BlackQueen:
			score -= 900
		case board.BlackKing:
			score -= 20000
		}
	}

	return score
}
