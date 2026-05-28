package board

func GeneratePawnMoves(b *Board, from int, moves *[]Move) {
	piece := b.Squares[from]
	if piece == Empty {
		return
	}
	if piece != WhitePawn && piece != BlackPawn {
		return
	}

	if piece == WhitePawn {
		generateWhitePawnMoves(b, from, moves)
	} else {
		generateBlackPawnMoves(b, from, moves)
	}
}

func generateWhitePawnMoves(b *Board, from int, moves *[]Move) {
	file := FileOf(from)
	rank := RankOf(from)
	oneStep := from + 8
	if oneStep < 64 && b.Squares[oneStep] == Empty {
		if rank == 6 {
			addWhitePromotions(from, oneStep, false, moves)
		} else {
			*moves = append(*moves, Move{
				From: from,
				To:   oneStep,
				Flag: Quiet,
			})
		}
		if rank == 1 && b.Squares[from+16] == Empty {
			*moves = append(*moves, Move{
				From: from,
				To:   from + 16,
				Flag: DoublePawnPush,
			})
		}
	}

	// Capture left
	if file > 0 {
		target := from + 7
		if target < 64 && ColorOf(b.Squares[target]) == Black {
			if rank == 6 {
				addWhitePromotions(from, target, true, moves)
			} else {
				*moves = append(*moves, Move{
					From: from,
					To:   target,
					Flag: Capture,
				})
			}
		}
		if target == b.EnPassant {
			*moves = append(*moves, Move{
				From: from,
				To:   target,
				Flag: EnPassant,
			})
		}
	}

	// Capture right
	if file < 7 {
		target := from + 9
		if target < 64 && ColorOf(b.Squares[target]) == Black {
			if rank == 6 {
				addWhitePromotions(from, target, true, moves)
			} else {
				*moves = append(*moves, Move{
					From: from,
					To:   target,
					Flag: Capture,
				})
			}
		}

		// En passant
		if target == b.EnPassant {
			*moves = append(*moves, Move{
				From: from,
				To:   target,
				Flag: EnPassant,
			})
		}
	}
}

func generateBlackPawnMoves(b *Board, from int, moves *[]Move) {
	file := FileOf(from)
	rank := RankOf(from)

	oneStep := from - 8

	// 1. Move forward one square
	if oneStep >= 0 && b.Squares[oneStep] == Empty {
		// Promotion
		if rank == 1 {
			addBlackPromotions(from, oneStep, false, moves)
		} else {
			*moves = append(*moves, Move{
				From: from,
				To:   oneStep,
				Flag: Quiet,
			})

			// 2. Move forward two squares from starting rank
			if rank == 6 {
				twoStep := from - 16
				if b.Squares[twoStep] == Empty {
					*moves = append(*moves, Move{
						From: from,
						To:   twoStep,
						Flag: DoublePawnPush,
					})
				}
			}
		}
	}

	// 3. Capture left from black's perspective
	if file > 0 {
		target := from - 9

		if target >= 0 && ColorOf(b.Squares[target]) == White {
			if rank == 1 {
				addBlackPromotions(from, target, true, moves)
			} else {
				*moves = append(*moves, Move{
					From: from,
					To:   target,
					Flag: Capture,
				})
			}
		}

		// En passant
		if target == b.EnPassant {
			*moves = append(*moves, Move{
				From: from,
				To:   target,
				Flag: EnPassant,
			})
		}
	}

	// 4. Capture right from black's perspective
	if file < 7 {
		target := from - 7

		if target >= 0 && ColorOf(b.Squares[target]) == White {
			if rank == 1 {
				addBlackPromotions(from, target, true, moves)
			} else {
				*moves = append(*moves, Move{
					From: from,
					To:   target,
					Flag: Capture,
				})
			}
		}

		// En passant
		if target == b.EnPassant {
			*moves = append(*moves, Move{
				From: from,
				To:   target,
				Flag: EnPassant,
			})
		}
	}
}

func addWhitePromotions(from, to int, isCapture bool, moves *[]Move) {
	flag := Promotion
	if isCapture {
		flag = PromotionCapture
	}
	promotionPieces := []Piece{
		WhiteQueen,
		WhiteRook,
		WhiteBishop,
		WhiteKnight,
	}
	for _, promo := range promotionPieces {
		*moves = append(*moves, Move{
			From:      from,
			To:        to,
			Promotion: promo,
			Flag:      flag,
		})
	}
}

func addBlackPromotions(from, to int, isCapture bool, moves *[]Move) {
	flag := Promotion
	if isCapture {
		flag = PromotionCapture
	}

	promotionPieces := []Piece{
		BlackQueen,
		BlackRook,
		BlackBishop,
		BlackKnight,
	}

	for _, promo := range promotionPieces {
		*moves = append(*moves, Move{
			From:      from,
			To:        to,
			Promotion: promo,
			Flag:      flag,
		})
	}
}
