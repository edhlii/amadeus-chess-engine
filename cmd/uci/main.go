package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/edhlii/amadeus-chess-engine/internal/board"
	"github.com/edhlii/amadeus-chess-engine/internal/search"
)

func squareToCoord(sq int) string {
	file := sq % 8
	rank := sq / 8
	return fmt.Sprintf("%c%d", 'a'+file, rank+1)
}

func moveToUCI(m board.Move) string {
	from := squareToCoord(m.From)
	to := squareToCoord(m.To)
	if m.Flag == board.Promotion || m.Flag == board.PromotionCapture {
		var p byte
		switch m.Promotion {
		case board.WhiteQueen, board.BlackQueen:
			p = 'q'
		case board.WhiteRook, board.BlackRook:
			p = 'r'
		case board.WhiteBishop, board.BlackBishop:
			p = 'b'
		case board.WhiteKnight, board.BlackKnight:
			p = 'n'
		}
		return from + to + string(p)
	}
	return from + to
}

func parseMoveUCI(s string, b *board.Board) (board.Move, error) {
	var m board.Move
	s = strings.TrimSpace(s)
	if len(s) < 4 {
		return m, fmt.Errorf("invalid move string")
	}

	fromFile := int(s[0] - 'a')
	fromRank := int(s[1] - '1')
	toFile := int(s[2] - 'a')
	toRank := int(s[3] - '1')
	from := fromRank*8 + fromFile
	to := toRank*8 + toFile
	m = board.NewMove(from, to)

	piece := b.Squares[from]

	// detect capture
	if b.Squares[to] != board.Empty {
		m.Flag = board.Capture
	}

	// detect pawn double push
	if piece == board.WhitePawn || piece == board.BlackPawn {
		if abs(to-from) == 16 {
			m.Flag = board.DoublePawnPush
		}
		// en-passant capture
		if to == b.EnPassant {
			m.Flag = board.EnPassant
		}
	}

	// promotions
	if len(s) == 5 {
		prom := s[4]
		switch prom {
		case 'q':
			if piece == board.WhitePawn {
				m.Promotion = board.WhiteQueen
			} else {
				m.Promotion = board.BlackQueen
			}
		case 'r':
			if piece == board.WhitePawn {
				m.Promotion = board.WhiteRook
			} else {
				m.Promotion = board.BlackRook
			}
		case 'b':
			if piece == board.WhitePawn {
				m.Promotion = board.WhiteBishop
			} else {
				m.Promotion = board.BlackBishop
			}
		case 'n':
			if piece == board.WhitePawn {
				m.Promotion = board.WhiteKnight
			} else {
				m.Promotion = board.BlackKnight
			}
		}
		if m.Flag == board.Capture {
			m.Flag = board.PromotionCapture
		} else {
			m.Flag = board.Promotion
		}
	}

	// castling detection: king moves two squares
	if piece == board.WhiteKing || piece == board.BlackKing {
		if abs((from%8)-(to%8)) == 2 {
			m.Flag = board.Castling
		}
	}

	return m, nil
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

func parseGoDepth(parts []string) (int, bool) {
	for i := 1; i < len(parts)-1; i++ {
		if parts[i] != "depth" {
			continue
		}

		depth, err := strconv.Atoi(parts[i+1])
		if err != nil || depth < 1 {
			return 0, false
		}

		return depth, true
	}

	return 0, false
}

func parseGoWAndBTime(parts []string) (int64, int64, int64, int64, bool) {
	var found bool
	var wtime int64 = -1
	var btime int64 = -1
	var winc int64 = 0
	var binc int64 = 0

	for i := 1; i < len(parts)-1; i++ {
		switch parts[i] {
		case "wtime":
			v, err := strconv.ParseInt(parts[i+1], 10, 64)
			if err == nil {
				wtime = v
				found = true
			}
		case "btime":
			v, err := strconv.ParseInt(parts[i+1], 10, 64)
			if err == nil {
				btime = v
				found = true
			}
		case "winc":
			v, err := strconv.ParseInt(parts[i+1], 10, 64)
			if err == nil {
				winc = v
				found = true
			}
		case "binc":
			v, err := strconv.ParseInt(parts[i+1], 10, 64)
			if err == nil {
				binc = v
				found = true
			}
		}
	}

	return wtime, btime, winc, binc, found
}

func parseGoMovetime(parts []string) (time.Duration, bool) {
	for i := 1; i < len(parts)-1; i++ {
		if parts[i] != "movetime" {
			continue
		}

		ms, err := strconv.Atoi(parts[i+1])
		if err != nil || ms < 0 {
			return 0, false
		}

		return time.Duration(ms) * time.Millisecond, true
	}

	return 0, false
}

func parseGoPerft(parts []string) (int, bool) {
	if len(parts) < 3 || parts[1] != "perft" {
		return 0, false
	}

	depth, err := strconv.Atoi(parts[2])
	if err != nil || depth < 1 {
		return 0, false
	}

	return depth, true
}

func perftNodes(b *board.Board, depth int) int64 {
	if depth == 0 {
		return 1
	}

	moves := board.GenerateLegalMoves(b)
	if depth == 1 {
		return int64(len(moves))
	}

	var nodes int64
	for _, move := range moves {
		undo := b.ApplyMove(move)
		nodes += perftNodes(b, depth-1)
		b.UnmakeMove(move, undo)
	}

	return nodes
}

func resetPositionState(b *board.Board, repetition map[board.PositionKey]int) {
	if repetition == nil {
		return
	}

	for key := range repetition {
		delete(repetition, key)
	}
	repetition[b.PositionKey()] = 1
}

func printPerft(b *board.Board, depth int) {
	var total int64
	moves := board.GenerateLegalMoves(b)
	for _, move := range moves {
		undo := b.ApplyMove(move)
		nodes := perftNodes(b, depth-1)
		b.UnmakeMove(move, undo)

		fmt.Printf("%s: %d\n", moveToUCI(move), nodes)
		total += nodes
	}

	fmt.Printf("nodes %d\n", total)
}

func main() {
	reader := bufio.NewReader(os.Stdin)
	b := board.NewStartPos()
	var wTimeMs int64
	var bTimeMs int64
	var wIncMs int64
	var bIncMs int64
	repetition := make(map[board.PositionKey]int)
	resetPositionState(&b, repetition)

	for {
		line, err := reader.ReadString('\n')
		if err != nil {
			os.Exit(0)
		}
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		parts := strings.Fields(line)
		cmd := parts[0]

		switch cmd {
		case "uci":
			fmt.Println("id name Amadeus")
			fmt.Println("id author edhlii")
			fmt.Println("uciok")
		case "isready":
			fmt.Println("readyok")
		case "ucinewgame":
			b = board.NewStartPos()
			resetPositionState(&b, repetition)
		case "position":
			// format: position [fen <fenstring> | startpos ]  moves ...
			if len(parts) >= 2 && parts[1] == "startpos" {
				b = board.NewStartPos()
				resetPositionState(&b, repetition)
				// apply moves if any
				if len(parts) > 2 {
					for i := 2; i < len(parts); i++ {
						if parts[i] == "moves" {
							for j := i + 1; j < len(parts); j++ {
								mvStr := parts[j]
								mv, err := parseMoveUCI(mvStr, &b)
								if err == nil {
									b.MakeMove(mv)
									repetition[b.PositionKey()]++
								}
							}
							break
						}
					}
				}
			} else if len(parts) >= 3 && parts[1] == "fen" {
				// collect fen string until "moves" or end
				fenParts := []string{}
				for i := 2; i < len(parts); i++ {
					if parts[i] == "moves" {
						break
					}
					fenParts = append(fenParts, parts[i])
				}
				fen := strings.Join(fenParts, " ")
				nb, err := board.FenToBoard(fen)
				if err == nil {
					b = nb
					resetPositionState(&b, repetition)
					idx := 2 + len(fenParts)
					if idx < len(parts) && parts[idx] == "moves" {
						for j := idx + 1; j < len(parts); j++ {
							mvStr := parts[j]
							mv, err := parseMoveUCI(mvStr, &b)
							if err == nil {
								b.MakeMove(mv)
								repetition[b.PositionKey()]++
							}
						}
					}
				}
			}
		case "go":
			// parse and store time controls if present
			if wt, bt, winc, binc, ok := parseGoWAndBTime(parts); ok {
				if wt >= 0 {
					wTimeMs = wt
				}
				if bt >= 0 {
					bTimeMs = bt
				}
				if winc >= 0 {
					wIncMs = winc
				}
				if binc >= 0 {
					bIncMs = binc
				}
			}
			if depth, ok := parseGoPerft(parts); ok {
				printPerft(&b, depth)
				continue
			}

			if movetime, ok := parseGoMovetime(parts); ok {
				mv, found := search.BestMoveWithinWithHistory(&b, movetime, repetition)
				if !found {
					fmt.Println("bestmove 0000")
				} else {
					fmt.Printf("bestmove %s\n", moveToUCI(mv))
				}
				continue
			}

			// if no explicit movetime but time controls were provided, allocate a budget
			if wTimeMs > 0 || bTimeMs > 0 {
				var alloc time.Duration
				if b.SideToMove == board.White && wTimeMs > 0 {
					remaining := wTimeMs
					inc := wIncMs
					if inc < 0 {
						inc = 0
					}
					moveTimeMs := remaining/30 + inc/2
					if moveTimeMs < 50 {
						moveTimeMs = 50
					}
					if moveTimeMs > 5000 {
						moveTimeMs = 5000
					}
					alloc = time.Duration(moveTimeMs) * time.Millisecond
				} else if b.SideToMove == board.Black && bTimeMs > 0 {
					remaining := bTimeMs
					inc := bIncMs
					if inc < 0 {
						inc = 0
					}
					moveTimeMs := remaining/30 + inc/2
					if moveTimeMs < 50 {
						moveTimeMs = 50
					}
					if moveTimeMs > 5000 {
						moveTimeMs = 5000
					}
					alloc = time.Duration(moveTimeMs) * time.Millisecond
				}
				if alloc > 0 {
					mv, found := search.BestMoveWithinWithHistory(&b, alloc, repetition)
					if !found {
						fmt.Println("bestmove 0000")
					} else {
						fmt.Printf("bestmove %s\n", moveToUCI(mv))
					}
					continue
				}
			}

			if depth, ok := parseGoDepth(parts); ok {
				mv, found := search.BestMoveAtDepthWithHistory(&b, depth, repetition)
				if !found {
					fmt.Println("bestmove 0000")
				} else {
					fmt.Printf("bestmove %s\n", moveToUCI(mv))
				}
				continue
			}

			// simple fallback: pick a random legal move immediately
			// mv, ok := search.RandomLegalMove(&b)
			// if !ok {
			// 	fmt.Println("bestmove 0000")
			// } else {
			// 	fmt.Printf("bestmove %s\n", moveToUCI(mv))
			// }
		case "quit":
			return
		case "stop":
			// nothing: our go is instantaneous
		default:
			// ignore unknown commands
		}
	}
}
