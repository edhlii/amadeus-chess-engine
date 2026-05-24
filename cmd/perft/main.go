package main

import (
	"log"

	"github.com/edhlii/amadeus-chess-engine/internal/board"
)

func main() {
	b := board.NewStartPos()
	log.Println("Side to move: ", b.SideToMove)
	log.Println("Piece on e1: ", b.Squares[4])

	moves := board.GeneratePseudoLegalMoves(&b)
	log.Println("Generate moves: ", len(moves))

	board.PrintBoard(b)
}
