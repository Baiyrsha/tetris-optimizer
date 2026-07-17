package main

import (
	"fmt"
	"os"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Println("ERROR")
		return
	}

	tetrominoes, err := ParseFile(os.Args[1])
	if err != nil {
		fmt.Println("ERROR")
		return
	}

	if len(tetrominoes) == 0 {
		fmt.Println("ERROR")
		return
	}

	board := Solve(tetrominoes)
	if board == nil {
		fmt.Println("ERROR")
		return
	}

	fmt.Println(BoardToString(board))
}
