package search

import (
	"time"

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

func negamaxTimed(b *board.Board, depth int, ply int, deadline time.Time) (int, bool) {
	if !deadline.IsZero() && time.Now().After(deadline) {
		return 0, false
	}

	moves := board.GenerateLegalMoves(b)
	if len(moves) == 0 {
		if board.IsInCheck(b, b.SideToMove) {
			return -mateScore + ply, true
		}
		return 0, true
	}

	if depth <= 0 {
		return sideToMoveScore(b), true
	}

	best := -mateScore
	for _, move := range moves {
		if !deadline.IsZero() && time.Now().After(deadline) {
			return 0, false
		}

		undo := b.ApplyMove(move)
		score, ok := negamaxTimed(b, depth-1, ply+1, deadline)
		b.UnmakeMove(move, undo)
		if !ok {
			return 0, false
		}

		score = -score
		if score > best {
			best = score
		}
	}

	return best, true
}

// BestMoveAtDepth returns the highest-scoring legal move using a simple negamax search.
func BestMoveAtDepth(b *board.Board, depth int) (board.Move, bool) {
	return bestMoveAtDepth(b, depth, time.Time{})
}

func bestMoveAtDepth(b *board.Board, depth int, deadline time.Time) (board.Move, bool) {
	moves := board.GenerateLegalMoves(b)
	if len(moves) == 0 {
		return board.Move{}, false
	}

	bestMove := moves[0]
	bestScore := -mateScore
	for _, move := range moves {
		if !deadline.IsZero() && time.Now().After(deadline) {
			return board.Move{}, false
		}

		undo := b.ApplyMove(move)
		score, ok := negamaxTimed(b, depth-1, 1, deadline)
		b.UnmakeMove(move, undo)
		if !ok {
			return board.Move{}, false
		}

		score = -score
		if score > bestScore {
			bestScore = score
			bestMove = move
		}
	}

	return bestMove, true
}

// BestMoveWithin searches iteratively until the time budget is exhausted and
// returns the best move from the deepest fully completed search.
func BestMoveWithin(b *board.Board, limit time.Duration) (board.Move, bool) {
	moves := board.GenerateLegalMoves(b)
	if len(moves) == 0 {
		return board.Move{}, false
	}

	if limit <= 0 {
		return moves[0], true
	}

	deadline := time.Now().Add(limit)
	bestMove := moves[0]
	foundCompletedDepth := false

	for depth := 1; ; depth++ {
		if time.Now().After(deadline) {
			break
		}

		move, found := bestMoveAtDepth(b, depth, deadline)
		if !found {
			break
		}

		bestMove = move
		foundCompletedDepth = true
	}

	if foundCompletedDepth {
		return bestMove, true
	}

	return moves[0], true
}
