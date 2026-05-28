package board

func GenerateRookMoves(b *Board, from int, moves *[]Move) {
	for i := from + 8; i < 64; i += 8 {
		if b.Squares[i] == Empty {
			*moves = append(*moves, Move{
				From: from,
				To:   i,
				Flag: Quiet,
			})
		} else {
			if ColorOf(b.Squares[i]) != ColorOf(b.Squares[from]) {
				*moves = append(*moves, Move{
					From: from,
					To:   i,
					Flag: Capture,
				})
			}
			break
		}
	}
	for i := from - 8; i >= 0; i -= 8 {
		if b.Squares[i] == Empty {
			*moves = append(*moves, Move{
				From: from,
				To:   i,
				Flag: Quiet,
			})
		} else {
			if ColorOf(b.Squares[i]) != ColorOf(b.Squares[from]) {
				*moves = append(*moves, Move{
					From: from,
					To:   i,
					Flag: Capture,
				})
			}
			break
		}
	}
	for i := from + 1; i%8 != 0; i++ {
		if b.Squares[i] == Empty {
			*moves = append(*moves, Move{
				From: from,
				To:   i,
				Flag: Quiet,
			})
		} else {
			if ColorOf(b.Squares[i]) != ColorOf(b.Squares[from]) {
				*moves = append(*moves, Move{
					From: from,
					To:   i,
					Flag: Capture,
				})
			}
			break
		}
	}
	for i := from - 1; i%8 != 7 && i >= 0; i-- {
		if b.Squares[i] == Empty {
			*moves = append(*moves, Move{
				From: from,
				To:   i,
				Flag: Quiet,
			})
		} else {
			if ColorOf(b.Squares[i]) != ColorOf(b.Squares[from]) {
				*moves = append(*moves, Move{
					From: from,
					To:   i,
					Flag: Capture,
				})
			}
			break
		}
	}
}

func GenerateBishopMoves(b *Board, from int, moves *[]Move) {
	for i := from + 9; i < 64 && i%8 != 0; i += 9 {
		if b.Squares[i] == Empty {
			*moves = append(*moves, Move{
				From: from,
				To:   i,
				Flag: Quiet,
			})
		} else {
			if ColorOf(b.Squares[i]) != ColorOf(b.Squares[from]) {
				*moves = append(*moves, Move{
					From: from,
					To:   i,
					Flag: Capture,
				})
			}
			break
		}
	}
	for i := from + 7; i < 64 && i%8 != 7; i += 7 {
		if b.Squares[i] == Empty {
			*moves = append(*moves, Move{
				From: from,
				To:   i,
				Flag: Quiet,
			})
		} else {
			if ColorOf(b.Squares[i]) != ColorOf(b.Squares[from]) {
				*moves = append(*moves, Move{
					From: from,
					To:   i,
					Flag: Capture,
				})
			}
			break
		}
	}
	for i := from - 7; i >= 0 && i%8 != 0; i -= 7 {
		if b.Squares[i] == Empty {
			*moves = append(*moves, Move{
				From: from,
				To:   i,
				Flag: Quiet,
			})
		} else {
			if ColorOf(b.Squares[i]) != ColorOf(b.Squares[from]) {
				*moves = append(*moves, Move{
					From: from,
					To:   i,
					Flag: Capture,
				})
			}
			break
		}
	}
	for i := from - 9; i >= 0 && i%8 != 7; i -= 9 {
		if b.Squares[i] == Empty {
			*moves = append(*moves, Move{
				From: from,
				To:   i,
				Flag: Quiet,
			})
		} else {
			if ColorOf(b.Squares[i]) != ColorOf(b.Squares[from]) {
				*moves = append(*moves, Move{
					From: from,
					To:   i,
					Flag: Capture,
				})
			}
			break
		}
	}
}

func GenerateQueenMoves(b *Board, from int, moves *[]Move) {
	GenerateRookMoves(b, from, moves)
	GenerateBishopMoves(b, from, moves)
}
