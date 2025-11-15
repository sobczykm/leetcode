package vs

import "testing"

type isValiSudokuInput struct {
	data  [][]byte
	valid bool
}

func TestIsValidSudoku(t *testing.T) {
	testCases := []isValiSudokuInput{
		{
			// Use []byte("...") to create each row quickly
			data: [][]byte{
				[]byte("53..7...."),
				[]byte("6..195..."),
				[]byte(".98....6."),
				[]byte("8...6...3"),
				[]byte("4..8.3..1"),
				[]byte("7...2...6"),
				[]byte(".6....28."),
				[]byte("...419..5"),
				[]byte("....8..79"),
			},
			valid: true,
		},
		{
			// Example invalid board (duplicate '8' in first column)
			data: [][]byte{
				[]byte("83..7...."),
				[]byte("6..195..."),
				[]byte(".98....6."),
				[]byte("8...6...3"),
				[]byte("4..8.3..1"),
				[]byte("7...2...6"),
				[]byte(".6....28."),
				[]byte("...419..5"),
				[]byte("....8..79"),
			},
			valid: false,
		},
	}

	for i, tc := range testCases {
		result := isValidSudoku(tc.data)
		if result != tc.valid {
			t.Errorf("case %d: got %v, expected %v", i, result, tc.valid)
		} else {
			t.Logf("case %d: got %v, expected %v", i, result, tc.valid)
		}
		return
	}
}
