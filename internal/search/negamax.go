package search

import (
	"github.com/edhlii/amadeus-chess-engine/internal/board"
	"github.com/edhlii/amadeus-chess-engine/internal/eval"
)

const mateScore = 100000

func sideToMoveScore(b *board.Board) int {
	score := eval.Evaluate(b)
	if b.SideToMove == board.Black {
		return -score
	}
	return score
}

func negamax(b *board.Board, depth int, ply int) int {
	moves := board.GenerateLegalMoves(b)
	if len(moves) == 0 {
		if board.IsInCheck(b, b.SideToMove) {
			return -mateScore + ply
		}
		return 0
	}

	if depth <= 0 {
		return sideToMoveScore(b)
	}

	best := -mateScore
	for _, move := range moves {
		undo := b.ApplyMove(move)
		score := -negamax(b, depth-1, ply+1)
		b.UnmakeMove(move, undo)
		if score > best {
			best = score
		}
	}

	return best
}

// BestMoveAtDepth returns the highest-scoring legal move using a simple negamax search.
func BestMoveAtDepth(b *board.Board, depth int) (board.Move, bool) {
	moves := board.GenerateLegalMoves(b)
	if len(moves) == 0 {
		return board.Move{}, false
	}

	bestMove := moves[0]
	bestScore := -mateScore
	for _, move := range moves {
		undo := b.ApplyMove(move)
		score := -negamax(b, depth-1, 1)
		b.UnmakeMove(move, undo)
		if score > bestScore {
			bestScore = score
			bestMove = move
		}
	}

	return bestMove, true
}
