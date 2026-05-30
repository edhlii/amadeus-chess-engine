package search

import (
	"sort"
	"time"

	"github.com/edhlii/amadeus-chess-engine/internal/board"
	"github.com/edhlii/amadeus-chess-engine/internal/eval"
)

const mateScore = 100000
const repetitionContempt = 25

const (
	moveScorePromotionCapture = 1_000_000
	moveScorePromotion        = 900_000
	moveScoreCapture          = 800_000
	moveScoreCastling         = 10_000
	moveScoreQuiet            = 0
)

func sideToMoveScore(b *board.Board) int {
	score := eval.Evaluate(b)
	if b.SideToMove == board.Black {
		return -score
	}
	return score
}

func pieceValue(p board.Piece) int {
	switch p {
	case board.WhitePawn, board.BlackPawn:
		return 100
	case board.WhiteKnight, board.BlackKnight:
		return 320
	case board.WhiteBishop, board.BlackBishop:
		return 330
	case board.WhiteRook, board.BlackRook:
		return 500
	case board.WhiteQueen, board.BlackQueen:
		return 900
	default:
		return 0
	}
}

func moveOrderScore(b *board.Board, move board.Move) int {
	moved := b.Squares[move.From]
	captured := b.Squares[move.To]

	switch move.Flag {
	case board.PromotionCapture:
		return moveScorePromotionCapture + pieceValue(move.Promotion)*10 + pieceValue(captured) - pieceValue(moved)
	case board.Promotion:
		return moveScorePromotion + pieceValue(move.Promotion)*10
	case board.EnPassant:
		return moveScoreCapture + 100 - pieceValue(moved)
	case board.Capture:
		return moveScoreCapture + pieceValue(captured)*10 - pieceValue(moved)
	case board.Castling:
		return moveScoreCastling
	default:
		if (moved == board.WhitePawn || moved == board.BlackPawn) && move.Flag == board.DoublePawnPush {
			return moveScoreQuiet + 50
		}
		return moveScoreQuiet
	}
}

func isQuiescenceMove(move board.Move) bool {
	return move.Flag == board.Capture || move.Flag == board.Promotion || move.Flag == board.PromotionCapture || move.Flag == board.EnPassant
}

func orderedLegalMoves(b *board.Board) []board.Move {
	moves := board.GenerateLegalMoves(b)
	sort.SliceStable(moves, func(i, j int) bool {
		si := moveOrderScore(b, moves[i])
		sj := moveOrderScore(b, moves[j])
		if si != sj {
			return si > sj
		}
		if moves[i].From != moves[j].From {
			return moves[i].From < moves[j].From
		}
		if moves[i].To != moves[j].To {
			return moves[i].To < moves[j].To
		}
		return moves[i].Promotion < moves[j].Promotion
	})
	return moves
}

func quiescence(
	b *board.Board,
	ply int,
	alpha int,
	beta int,
	deadline time.Time,
	repetition map[board.PositionKey]int,
) (int, bool) {
	if !deadline.IsZero() && time.Now().After(deadline) {
		return 0, false
	}

	if repetition != nil {
		if count := repetition[b.PositionKey()]; count >= 3 {
			return repetitionContempt, true
		}
	}

	moves := orderedLegalMoves(b)
	if len(moves) == 0 {
		if board.IsInCheck(b, b.SideToMove) {
			return -mateScore + ply, true
		}
		return 0, true
	}

	standPat := sideToMoveScore(b)
	if standPat >= beta {
		return standPat, true
	}
	if standPat > alpha {
		alpha = standPat
	}

	best := standPat
	for _, move := range moves {
		if !isQuiescenceMove(move) {
			continue
		}

		if !deadline.IsZero() && time.Now().After(deadline) {
			return 0, false
		}

		undo := b.ApplyMove(move)
		var childKey board.PositionKey
		if repetition != nil {
			childKey = b.PositionKey()
			repetition[childKey]++
		}

		score, ok := quiescence(b, ply+1, -beta, -alpha, deadline, repetition)

		if repetition != nil {
			repetition[childKey]--
			if repetition[childKey] == 0 {
				delete(repetition, childKey)
			}
		}
		b.UnmakeMove(move, undo)
		if !ok {
			return 0, false
		}

		score = -score
		if score > best {
			best = score
		}
		if score > alpha {
			alpha = score
		}
		if alpha >= beta {
			break
		}
	}

	return best, true
}

func negamax(
	b *board.Board,
	depth int,
	ply int,
	alpha int,
	beta int,
	deadline time.Time,
	repetition map[board.PositionKey]int,
) (int, bool) {
	if !deadline.IsZero() && time.Now().After(deadline) {
		return 0, false
	}

	if repetition != nil {
		if count := repetition[b.PositionKey()]; count >= 3 {
			return repetitionContempt, true
		}
	}

	moves := orderedLegalMoves(b)
	if len(moves) == 0 {
		if board.IsInCheck(b, b.SideToMove) {
			return -mateScore + ply, true
		}
		return 0, true
	}

	if depth <= 0 {
		return quiescence(b, ply, alpha, beta, deadline, repetition)
	}

	best := -mateScore
	for _, move := range moves {
		if alpha >= beta {
			break
		}

		if !deadline.IsZero() && time.Now().After(deadline) {
			return 0, false
		}

		undo := b.ApplyMove(move)
		var childKey board.PositionKey
		if repetition != nil {
			childKey = b.PositionKey()
			repetition[childKey]++
		}

		score, ok := negamax(b, depth-1, ply+1, -beta, -alpha, deadline, repetition)

		if repetition != nil {
			repetition[childKey]--
			if repetition[childKey] == 0 {
				delete(repetition, childKey)
			}
		}
		b.UnmakeMove(move, undo)
		if !ok {
			return 0, false
		}

		score = -score
		if score > best {
			best = score
		}
		if score > alpha {
			alpha = score
		}
		if alpha >= beta {
			break
		}
	}

	return best, true
}

// BestMoveAtDepth returns the highest-scoring legal move using a simple negamax search.
func BestMoveAtDepth(b *board.Board, depth int) (board.Move, bool) {
	return BestMoveAtDepthWithHistory(b, depth, nil)
}

// BestMoveAtDepthWithHistory searches using repetition counts from the current game history.
func BestMoveAtDepthWithHistory(b *board.Board, depth int, repetition map[board.PositionKey]int) (board.Move, bool) {
	return bestMoveAtDepth(b, depth, time.Time{}, repetition)
}

func bestMoveAtDepth(b *board.Board, depth int, deadline time.Time, repetition map[board.PositionKey]int) (board.Move, bool) {
	moves := orderedLegalMoves(b)
	if len(moves) == 0 {
		return board.Move{}, false
	}

	bestMove := moves[0]
	bestScore := -mateScore
	alpha := -mateScore
	beta := mateScore
	for _, move := range moves {
		if alpha >= beta {
			break
		}

		if !deadline.IsZero() && time.Now().After(deadline) {
			return board.Move{}, false
		}

		undo := b.ApplyMove(move)
		var childKey board.PositionKey
		if repetition != nil {
			childKey = b.PositionKey()
			repetition[childKey]++
		}

		score, ok := negamax(b, depth-1, 1, -beta, -alpha, deadline, repetition)

		if repetition != nil {
			repetition[childKey]--
			if repetition[childKey] == 0 {
				delete(repetition, childKey)
			}
		}
		b.UnmakeMove(move, undo)
		if !ok {
			return board.Move{}, false
		}

		score = -score
		if score > bestScore {
			bestScore = score
			bestMove = move
		}
		if score > alpha {
			alpha = score
		}
		if alpha >= beta {
			break
		}
	}

	return bestMove, true
}

// BestMoveWithin searches iteratively until the time budget is exhausted and
// returns the best move from the deepest fully completed search.
func BestMoveWithin(b *board.Board, limit time.Duration) (board.Move, bool) {
	return BestMoveWithinWithHistory(b, limit, nil)
}

// BestMoveWithinWithHistory searches iteratively while respecting a repetition table.
func BestMoveWithinWithHistory(b *board.Board, limit time.Duration, repetition map[board.PositionKey]int) (board.Move, bool) {
	moves := orderedLegalMoves(b)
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

		move, found := bestMoveAtDepth(b, depth, deadline, repetition)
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
