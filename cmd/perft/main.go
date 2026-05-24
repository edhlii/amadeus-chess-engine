package main

import (
	"fmt"

	"github.com/edhlii/amadeus-chess-engine/internal/board"
)

func main() {
	b := board.NewStartPos()

	moves := board.GeneratePseudoLegalMoves(&b)

	for _, move := range moves {
		fmt.Printf("%d -> %d flag=%d promo=%d\n",
			move.From,
			move.To,
			move.Flag,
			move.Promotion,
		)
	}

	fmt.Println("Total moves:", len(moves))
}
