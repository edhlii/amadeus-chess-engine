package board

func GenerateKingMoves(b *Board, from int, moves *[]Move) {
    piece := b.Squares[from]
    if piece == Empty {
        return
    }

    file := FileOf(from)
    rank := RankOf(from)
    color := ColorOf(piece)

    fileOffsets := [8]int{1, 1, 0, -1, -1, -1, 0, 1}
    rankOffsets := [8]int{0, 1, 1, 1, 0, -1, -1, -1}

    for i := 0; i < 8; i++ {
        tf := file + fileOffsets[i]
        tr := rank + rankOffsets[i]
        if IsInBoard(tf, tr) {
            target := PosOf(tf, tr)
            if b.Squares[target] == Empty {
                *moves = append(*moves, Move{
                    From: from,
                    To:   target,
                    Flag: Quiet,
                })
            } else if IsEnemy(b.Squares[target], color) {
                *moves = append(*moves, Move{
                    From: from,
                    To:   target,
                    Flag: Capture,
                })
            }
        }
    }
}
