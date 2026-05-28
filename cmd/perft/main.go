package main

import (
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/edhlii/amadeus-chess-engine/internal/board"
)

func findKingSquare(b *board.Board, c board.Color) int {
	for i, p := range b.Squares {
		if c == board.White && p == board.WhiteKing {
			return i
		}
		if c == board.Black && p == board.BlackKing {
			return i
		}
	}
	return -1
}

func perft(b *board.Board, depth int) int64 {
	if depth == 0 {
		return 1
	}

	var nodes int64
	moves := GenerateMovesSafe(b)

	for _, m := range moves {
		u := b.ApplyMove(m)

		// If the side that just moved is in check after the move, it's illegal
		if king := findKingSquare(b, u.PrevSide); king >= 0 {
			if board.IsSquareAttacked(b, king, b.SideToMove) {
				b.UnmakeMove(m, u)
				continue
			}
		}

		nodes += perft(b, depth-1)
		b.UnmakeMove(m, u)
	}

	return nodes
}

// GenerateMovesSafe returns pseudo-legal moves (from movegen) — kept as a
// thin wrapper to make the perft code clearer.
func GenerateMovesSafe(b *board.Board) []board.Move {
	return board.GeneratePseudoLegalMoves(b)
}

func main() {
	var depth int
	var fen string

	flag.IntVar(&depth, "depth", 5, "perft depth")
	flag.StringVar(&fen, "fen", "", "FEN string (optional)")
	flag.Parse()

	var b board.Board
	if fen != "" {
		bb, err := board.FenToBoard(fen)
		if err != nil {
			fmt.Fprintf(os.Stderr, "invalid FEN: %v\n", err)
			os.Exit(1)
		}
		b = bb
	} else {
		b = board.NewStartPos()
	}

	fmt.Printf("Perft on FEN: %s\n", func() string {
		if fen != "" {
			return fen
		}
		return "startpos"
	}())

	for d := 1; d <= depth; d++ {
		start := time.Now()
		nodes := perft(&b, d)
		elapsed := time.Since(start)
		fmt.Printf("depth %d: %d nodes  (%.3fs)\n", d, nodes, elapsed.Seconds())
	}
}
