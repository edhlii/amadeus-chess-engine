package eval

import "github.com/edhlii/amadeus-chess-engine/internal/board"

const (
	pawnValue   = 100
	knightValue = 320
	bishopValue = 330
	rookValue   = 500
	queenValue  = 900
	kingValue   = 20000
)

// Piece-square tables (white perspective): index 0 is a1, 63 is h8.
var pawnPST = [64]int{
	0, 0, 0, 0, 0, 0, 0, 0,
	5, 10, 10, -20, -20, 10, 10, 5,
	5, -5, -10, 0, 0, -10, -5, 5,
	0, 0, 0, 20, 20, 0, 0, 0,
	5, 5, 10, 25, 25, 10, 5, 5,
	10, 10, 20, 30, 30, 20, 10, 10,
	50, 50, 50, 50, 50, 50, 50, 50,
	0, 0, 0, 0, 0, 0, 0, 0,
}

var knightPST = [64]int{
	-50, -40, -30, -30, -30, -30, -40, -50,
	-40, -20, 0, 0, 0, 0, -20, -40,
	-30, 0, 10, 15, 15, 10, 0, -30,
	-30, 5, 15, 20, 20, 15, 5, -30,
	-30, 0, 15, 20, 20, 15, 0, -30,
	-30, 5, 10, 15, 15, 10, 5, -30,
	-40, -20, 0, 5, 5, 0, -20, -40,
	-50, -40, -30, -30, -30, -30, -40, -50,
}

var bishopPST = [64]int{
	-20, -10, -10, -10, -10, -10, -10, -20,
	-10, 0, 0, 0, 0, 0, 0, -10,
	-10, 0, 5, 10, 10, 5, 0, -10,
	-10, 5, 5, 10, 10, 5, 5, -10,
	-10, 0, 10, 10, 10, 10, 0, -10,
	-10, 10, 10, 10, 10, 10, 10, -10,
	-10, 5, 0, 0, 0, 0, 5, -10,
	-20, -10, -10, -10, -10, -10, -10, -20,
}

var rookPST = [64]int{
	0, 0, 0, 0, 0, 0, 0, 0,
	5, 10, 10, 10, 10, 10, 10, 5,
	-5, 0, 0, 0, 0, 0, 0, -5,
	-5, 0, 0, 0, 0, 0, 0, -5,
	-5, 0, 0, 0, 0, 0, 0, -5,
	-5, 0, 0, 0, 0, 0, 0, -5,
	-5, 0, 0, 0, 0, 0, 0, -5,
	0, 0, 0, 5, 5, 0, 0, 0,
}

var queenPST = [64]int{
	-20, -10, -10, -5, -5, -10, -10, -20,
	-10, 0, 0, 0, 0, 0, 0, -10,
	-10, 0, 5, 5, 5, 5, 0, -10,
	-5, 0, 5, 5, 5, 5, 0, -5,
	0, 0, 5, 5, 5, 5, 0, -5,
	-10, 5, 5, 5, 5, 5, 0, -10,
	-10, 0, 5, 0, 0, 0, 0, -10,
	-20, -10, -10, -5, -5, -10, -10, -20,
}

var kingPST = [64]int{
	-30, -40, -40, -50, -50, -40, -40, -30,
	-30, -40, -40, -50, -50, -40, -40, -30,
	-30, -40, -40, -50, -50, -40, -40, -30,
	-30, -40, -40, -50, -50, -40, -40, -30,
	-20, -30, -30, -40, -40, -30, -30, -20,
	-10, -20, -20, -20, -20, -20, -20, -10,
	20, 20, 0, 0, 0, 0, 20, 20,
	20, 30, 10, 0, 0, 10, 30, 20,
}

// Evaluate returns a material+piece-square evaluation in centipawns.
// Positive means advantage for White, negative for Black.
func Evaluate(b *board.Board) int {
	score := 0

	for sq, p := range b.Squares {
		switch p {
		case board.WhitePawn:
			score += pawnValue + pawnPST[sq]
		case board.WhiteKnight:
			score += knightValue + knightPST[sq]
		case board.WhiteBishop:
			score += bishopValue + bishopPST[sq]
		case board.WhiteRook:
			score += rookValue + rookPST[sq]
		case board.WhiteQueen:
			score += queenValue + queenPST[sq]
		case board.WhiteKing:
			score += kingValue + kingPST[sq]

		case board.BlackPawn:
			score -= pawnValue + pawnPST[mirrorSquare(sq)]
		case board.BlackKnight:
			score -= knightValue + knightPST[mirrorSquare(sq)]
		case board.BlackBishop:
			score -= bishopValue + bishopPST[mirrorSquare(sq)]
		case board.BlackRook:
			score -= rookValue + rookPST[mirrorSquare(sq)]
		case board.BlackQueen:
			score -= queenValue + queenPST[mirrorSquare(sq)]
		case board.BlackKing:
			score -= kingValue + kingPST[mirrorSquare(sq)]
		}
	}

	return score
}

func mirrorSquare(sq int) int {
	file := sq % 8
	rank := sq / 8
	return (7-rank)*8 + file
}
