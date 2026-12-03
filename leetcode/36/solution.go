package solution

import "math"

const empty = byte(46)

func isValidSudoku(board [][]byte) bool {
	rows := make([]map[byte]struct{}, 0, len(board))
	cols := make([]map[byte]struct{}, 0, len(board))
	squares := make([]map[byte]struct{}, 0, len(board))
	boxSize := int(math.Sqrt(float64(len(board))))

	rows = preallocMaps(rows)
	cols = preallocMaps(cols)
	squares = preallocMaps(squares)

	for row := range board {
		for col, num := range board[row] {
			if num == empty {
				continue
			}

			if _, ok := rows[row][num]; ok {
				return false // duplicate in same row
			}

			if _, ok := cols[col][num]; ok {
				return false // duplicate in same col
			}

			if _, ok := squares[(row/3)*boxSize+col/3][num]; ok {
				return false // duplicate in same sq
			}

			rows[row][num] = struct{}{}
			cols[col][num] = struct{}{}
			squares[(row/3)*boxSize+col/3][num] = struct{}{}
		}
	}

	return true
}

func preallocMaps(list []map[byte]struct{}) []map[byte]struct{} {
	size := cap(list)
	for i := 0; i < size; i++ {
		list = append(list, make(map[byte]struct{}))
	}

	return list
}
