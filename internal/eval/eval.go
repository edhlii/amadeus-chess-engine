package eval

import "github.com/edhlii/amadeus-chess-engine/internal/board"

const (
	pawnValue   = 100
	knightValue = 320
	bishopValue = 330
	rookValue   = 500
	queenValue  = 900
	// kingValue   = 20000
)

// Piece-square tables (white perspective): index 0 is a1, 63 is h8.
var pawnPST = [64]int{
	0, 0, 0, 0, 0, 0, 0, 0,
	5, 10, 10, -20, -20, 10, 10, 5,
	5, -5, -10, 0, 0, -10, -5, 5,
	0, 0, 0, 20, 20, 0, 0, 0,
	5, 5, 10, 25, 25, 10, 5, 5,
	10, 10, 20, 30, 30, 20, 10, 10,
	30, 30, 30, 35, 35, 30, 30, 30,
	0, 0, 0, 0, 0, 0, 0, 0,
}

var knightPST = [64]int{
	-50, -30, -30, -30, -30, -30, -30, -50,
	-40, -20, 0, 0, 0, 0, -20, -40,
	-30, 0, 10, 15, 15, 10, 0, -30,
	-30, 5, 15, 20, 20, 15, 5, -30,
	-30, 0, 15, 20, 20, 15, 0, -30,
	-30, 5, 10, 15, 15, 10, 5, -30,
	-40, -20, 0, 5, 5, 0, -20, -40,
	-50, -30, -30, -30, -30, -30, -30, -50,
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

var kingMidgamePST = [64]int{
	-30, -40, -40, -50, -50, -40, -40, -30,
	-30, -40, -40, -50, -50, -40, -40, -30,
	-30, -40, -40, -50, -50, -40, -40, -30,
	-30, -40, -40, -50, -50, -40, -40, -30,
	-20, -30, -30, -40, -40, -30, -30, -20,
	-10, -20, -20, -20, -20, -20, -20, -10,
	20, 20, 0, 0, 0, 0, 20, 20,
	20, 30, 10, 0, 0, 10, 30, 20,
}

var kingEndgamePST = [64]int{
	-50, -30, -20, -10, -10, -20, -30, -50,
	-30, -20, -10, 0, 0, -10, -20, -30,
	-20, -10, 0, 10, 10, 0, -10, -20,
	-10, 0, 10, 20, 20, 10, 0, -10,
	-10, 0, 10, 20, 20, 10, 0, -10,
	-20, -10, 0, 10, 10, 0, -10, -20,
	-30, -20, -10, 0, 0, -10, -20, -30,
	-50, -30, -20, -10, -10, -20, -30, -50,
}

func gamePhase(b *board.Board) int {
	phase := 0
	for _, p := range b.Squares {
		switch p {
		case board.WhiteKnight, board.BlackKnight,
			board.WhiteBishop, board.BlackBishop:
			phase += 1
		case board.WhiteRook, board.BlackRook:
			phase += 2
		case board.WhiteQueen, board.BlackQueen:
			phase += 4
		}
	}
	if phase > 24 {
		phase = 24
	}
	return phase // 24 = opening/middlegame, 0 = endgame
}

func taperedScore(mg, eg, phase int) int {
	return (mg*phase + eg*(24-phase)) / 24
}

// Evaluate returns a material+piece-square evaluation in centipawns.
// Positive means advantage for White, negative for Black.
func Evaluate(b *board.Board) int {
	score := 0
	phase := gamePhase(b)

	for sq, p := range b.Squares {
		switch p {
		case board.WhitePawn:
			score += pawnValue + pawnPST[sq]
			// passed pawn bonus
			score += passedPawnBonus(sq, true, b)
		case board.WhiteKnight:
			score += knightValue + knightPST[sq]
		case board.WhiteBishop:
			score += bishopValue + bishopPST[sq]
		case board.WhiteRook:
			score += rookValue + rookPST[sq]
		case board.WhiteQueen:
			score += queenValue + queenPST[sq]
		case board.WhiteKing:
			mg := kingMidgamePST[sq]
			eg := kingEndgamePST[sq]
			score += taperedScore(mg, eg, phase)

		case board.BlackPawn:
			score -= pawnValue + pawnPST[mirrorSquare(sq)]
			// passed pawn bonus for black (subtract from white perspective)
			score -= passedPawnBonus(sq, false, b)
		case board.BlackKnight:
			score -= knightValue + knightPST[mirrorSquare(sq)]
		case board.BlackBishop:
			score -= bishopValue + bishopPST[mirrorSquare(sq)]
		case board.BlackRook:
			score -= rookValue + rookPST[mirrorSquare(sq)]
		case board.BlackQueen:
			score -= queenValue + queenPST[mirrorSquare(sq)]
		case board.BlackKing:
			mg := kingMidgamePST[mirrorSquare(sq)]
			eg := kingEndgamePST[mirrorSquare(sq)]
			score -= taperedScore(mg, eg, phase)
		}
	}

	return score
}

func mirrorSquare(sq int) int {
	file := sq % 8
	rank := sq / 8
	return (7-rank)*8 + file
}

// passedPawnBonus returns a centipawn bonus for a passed pawn located at sq.
// For white pawns, higher ranks (closer to promotion) get bigger bonuses.
// Bonus mapping (distance to promotion -> bonus): 3->20, 2->50, 1->80, 0->100.
func passedPawnBonus(sq int, isWhite bool, b *board.Board) int {
	// quick check: must be a pawn of correct color
	p := b.Squares[sq]
	if isWhite {
		if p != board.WhitePawn {
			return 0
		}
	} else {
		if p != board.BlackPawn {
			return 0
		}
	}

	if !isPassedPawn(sq, b) {
		return 0
	}

	rank := sq / 8
	var dist int
	if isWhite {
		dist = 7 - rank
	} else {
		dist = rank
	}

	switch dist {
	case 3:
		return 20
	case 2:
		return 50
	case 1:
		return 80
	case 0:
		return 100
	default:
		return 0
	}
}

// isPassedPawn returns true if the pawn at sq has no opposing pawns on the
// same file or adjacent files ahead of it (towards promotion).
func isPassedPawn(sq int, b *board.Board) bool {
	file := sq % 8
	rank := sq / 8
	p := b.Squares[sq]
	if p == board.Empty {
		return false
	}

	if board.IsWhite(p) {
		// check for black pawns ahead on same/adjacent files
		for f := file - 1; f <= file+1; f++ {
			if f < 0 || f > 7 {
				continue
			}
			for r := rank + 1; r <= 7; r++ {
				if b.Squares[r*8+f] == board.BlackPawn {
					return false
				}
			}
		}
		return true
	}

	if board.IsBlack(p) {
		// check for white pawns ahead (towards rank 0)
		for f := file - 1; f <= file+1; f++ {
			if f < 0 || f > 7 {
				continue
			}
			for r := rank - 1; r >= 0; r-- {
				if b.Squares[r*8+f] == board.WhitePawn {
					return false
				}
			}
		}
		return true
	}

	return false
}
