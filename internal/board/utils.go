package board

import "log"

func PrintBoard(b Board) {
	log.Print("Board:\n")
	print("  a  b  c  d  e  f  g  h\n")
	for rank := 7; rank >= 0; rank-- {
		print(rank+1, " ")
		for file := 0; file < 8; file++ {
			sq := rank*8 + file
			piece := b.Squares[sq]
			switch piece {
			case Empty:
				print(".  ")
			case WhitePawn:
				print("WP ")
			case WhiteKnight:
				print("WN ")
			case WhiteBishop:
				print("WB ")
			case WhiteRook:
				print("WR ")
			case WhiteQueen:
				print("WQ ")
			case WhiteKing:
				print("WK ")
			case BlackPawn:
				print("BP ")
			case BlackKnight:
				print("BN ")
			case BlackBishop:
				print("BB ")
			case BlackRook:
				print("BR ")
			case BlackQueen:
				print("BQ ")
			case BlackKing:
				print("BK ")
			default:
				print(piece, " ")
			}
		}
		println()
	}
}
