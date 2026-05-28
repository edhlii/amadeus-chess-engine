package board

type MoveFlag uint8

const (
	Quiet MoveFlag = iota
	DoublePawnPush
	Capture
	Promotion
	PromotionCapture
	EnPassant
	Castling
)

type Move struct {
	From      int
	To        int
	Promotion Piece
	Flag      MoveFlag
}

func NewMove(from, to int) Move {
	return Move{
		From: from,
		To:   to,
		Flag: Quiet,
	}
}
