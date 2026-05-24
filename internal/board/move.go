package board

type Move struct {
	From      int
	To        int
	Promotion Piece
}

func NewMove(from, to int) Move {
	return Move{
		From: from,
		To:   to,
	}
}
