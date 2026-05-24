package board

func GenerateKnightMoves(b *Board, from int, moves *[]Move) {
	file := FileOf(from)
	rank := RankOf(from)
	color := ColorOf(b.Squares[from])
	fileOffsets := [8]int{1, 2, 2, 1, -1, -2, -2, -1}
	rankOffsets := [8]int{-2, -1, 1, 2, 2, 1, -1, -2}
	for i := range 8 {
		targetFile := file + fileOffsets[i]
		targetRank := rank + rankOffsets[i]
		if IsInBoard(targetFile, targetRank) {
			target := PosOf(targetFile, targetRank)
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
