package vs

import "fmt"

func check9(row []byte, isValid *bool) {
	seen := make([]bool, 9)
	for _, cell := range row {
		if cell == '.' {
			continue
		}
		if cell < '1' || cell > '9' {
			*isValid = false
			return
		}
		idx := cell - '1'
		if seen[idx] {
			*isValid = false
			return
		}
		seen[idx] = true
	}

}

func isValidSudoku(board [][]byte) bool {
	isValid := true

	for i := 0; i < 9; i++ {
		//check row
		check9(board[i], &isValid)
		column := make([]byte, 9)
		for j := 0; j < 9; j++ {
			column[j] = board[j][i]
		}
		//check column
		check9(column, &isValid)
	}
	//box := make([]byte, 9)
	for i := 0; i < 3; i++ {
		for j := 0; j < 3; j++ {
			fmt.Print(string(board[i][j]))
		}
		fmt.Println("\n------")
	}

	return isValid
}
