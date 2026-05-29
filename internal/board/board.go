package board

import (
	"fmt"
	"strconv"
	"strings"
)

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

type PositionKey struct {
	Squares        [64]Piece
	SideToMove     Color
	CastlingRights uint8
	EnPassant      int
}

// PositionKey returns the game-state fields that matter for repetition detection.
func (b *Board) PositionKey() PositionKey {
	return PositionKey{
		Squares:        b.Squares,
		SideToMove:     b.SideToMove,
		CastlingRights: b.CastlingRights,
		EnPassant:      b.EnPassant,
	}
}

func NewStartPos() Board {
	b := Board{
		SideToMove: White,
		EnPassant:  -1,
		Fullmove:   1,
	}
	// enable all castling rights for the starting position: KQkq
	b.CastlingRights |= 1 << 0
	b.CastlingRights |= 1 << 1
	b.CastlingRights |= 1 << 2
	b.CastlingRights |= 1 << 3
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

func FenToBoard(fen string) (Board, error) {
	b := Board{
		EnPassant: -1,
		Fullmove:  1,
	}

	parts := strings.Fields(fen)
	if len(parts) < 4 {
		return b, fmt.Errorf("invalid FEN: expected at least 4 fields")
	}

	// Piece placement
	ranks := strings.Split(parts[0], "/")
	if len(ranks) != 8 {
		return b, fmt.Errorf("invalid FEN: expected 8 ranks")
	}

	for r := 0; r < 8; r++ {
		file := 0

		for _, ch := range ranks[r] {
			if ch >= '1' && ch <= '8' {
				file += int(ch - '0')
				if file > 8 {
					return b, fmt.Errorf("invalid FEN: too many squares in rank %d", r)
				}
				continue
			}

			if file >= 8 {
				return b, fmt.Errorf("invalid FEN: too many pieces in rank %d", r)
			}

			sq := (7-r)*8 + file

			switch ch {
			case 'p':
				b.Squares[sq] = BlackPawn
			case 'r':
				b.Squares[sq] = BlackRook
			case 'n':
				b.Squares[sq] = BlackKnight
			case 'b':
				b.Squares[sq] = BlackBishop
			case 'q':
				b.Squares[sq] = BlackQueen
			case 'k':
				b.Squares[sq] = BlackKing

			case 'P':
				b.Squares[sq] = WhitePawn
			case 'R':
				b.Squares[sq] = WhiteRook
			case 'N':
				b.Squares[sq] = WhiteKnight
			case 'B':
				b.Squares[sq] = WhiteBishop
			case 'Q':
				b.Squares[sq] = WhiteQueen
			case 'K':
				b.Squares[sq] = WhiteKing

			default:
				return b, fmt.Errorf("invalid FEN: invalid piece character %q", ch)
			}

			file++
		}

		if file != 8 {
			return b, fmt.Errorf("invalid FEN: rank %d has %d squares", r, file)
		}
	}

	// Side to move
	switch parts[1] {
	case "w":
		b.SideToMove = White
	case "b":
		b.SideToMove = Black
	default:
		return b, fmt.Errorf("invalid FEN: invalid side to move %q", parts[1])
	}

	// Castling rights
	if parts[2] != "-" {
		for _, ch := range parts[2] {
			switch ch {
			case 'K':
				b.CastlingRights |= 1 << 0
			case 'Q':
				b.CastlingRights |= 1 << 1
			case 'k':
				b.CastlingRights |= 1 << 2
			case 'q':
				b.CastlingRights |= 1 << 3
			default:
				return b, fmt.Errorf("invalid FEN: invalid castling right %q", ch)
			}
		}
	}

	// En passant
	if parts[3] != "-" {
		ep := parts[3]

		if len(ep) != 2 {
			return b, fmt.Errorf("invalid FEN: invalid en passant square %q", ep)
		}

		file := int(ep[0] - 'a')
		rank := int(ep[1] - '1')

		if file < 0 || file >= 8 || rank < 0 || rank >= 8 {
			return b, fmt.Errorf("invalid FEN: invalid en passant square %q", ep)
		}

		b.EnPassant = rank*8 + file
	}

	// Halfmove clock
	if len(parts) > 4 {
		v, err := strconv.Atoi(parts[4])
		if err != nil {
			return b, fmt.Errorf("invalid FEN: invalid halfmove clock")
		}
		b.HalfmoveClock = v
	}

	// Fullmove number
	if len(parts) > 5 {
		v, err := strconv.Atoi(parts[5])
		if err != nil {
			return b, fmt.Errorf("invalid FEN: invalid fullmove number")
		}
		b.Fullmove = v
	}

	return b, nil
}
