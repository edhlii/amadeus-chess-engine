package board

type Color uint8

const (
	None Color = iota
	White
	Black
)

type Piece uint8

const (
	Empty Piece = iota

	WhitePawn
	WhiteKnight
	WhiteBishop
	WhiteRook
	WhiteQueen
	WhiteKing

	BlackPawn
	BlackKnight
	BlackBishop
	BlackRook
	BlackQueen
	BlackKing
)

type Board struct {
	Squares        [64]Piece
	SideToMove     Color
	CastlingRights uint8
	EnPassant      int // -1 if none
	HalfmoveClock  int
	Fullmove       int
}

func NewStartPos() Board {
	b := Board{
		SideToMove: White,
		EnPassant:  -1,
		Fullmove:   1,
	}
	b.Squares[0] = WhiteRook
	b.Squares[1] = WhiteKnight
	b.Squares[2] = WhiteBishop
	b.Squares[3] = WhiteQueen
	b.Squares[4] = WhiteKing
	b.Squares[5] = WhiteBishop
	b.Squares[6] = WhiteKnight
	b.Squares[7] = WhiteRook
	for i := 8; i < 16; i++ {
		b.Squares[i] = WhitePawn
	}

	for i := 48; i < 56; i++ {
		b.Squares[i] = BlackPawn
	}
	b.Squares[56] = BlackRook
	b.Squares[57] = BlackKnight
	b.Squares[58] = BlackBishop
	b.Squares[59] = BlackQueen
	b.Squares[60] = BlackKing
	b.Squares[61] = BlackBishop
	b.Squares[62] = BlackKnight
	b.Squares[63] = BlackRook

	return b
}
