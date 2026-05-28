package search

import (
	"math/rand"
	"sync"
	"time"

	"github.com/edhlii/amadeus-chess-engine/internal/board"
)

var (
	rng   = rand.New(rand.NewSource(time.Now().UnixNano()))
	rngMu sync.Mutex
)

// RandomLegalMove returns a random legal move for the current side to move.
func RandomLegalMove(b *board.Board) (board.Move, bool) {
	moves := board.GenerateLegalMoves(b)
	if len(moves) == 0 {
		return board.Move{}, false
	}

	rngMu.Lock()
	move := moves[rng.Intn(len(moves))]
	rngMu.Unlock()

	return move, true
}

// MakeRandomMove picks a random legal move and applies it to the board.
func MakeRandomMove(b *board.Board) (board.Move, bool) {
	move, ok := RandomLegalMove(b)
	if !ok {
		return board.Move{}, false
	}

	b.MakeMove(move)
	return move, true
}
