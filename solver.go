package main

import (
	"math"
)

func rotateCells(cells [4]Point) [4]Point {
	var rotated [4]Point
	for i := 0; i < 4; i++ {
		rotated[i] = Point{X: cells[i].Y, Y: -cells[i].X}
	}
	return normalize(rotated)
}

func getRotations(cells [4]Point) [][4]Point {
	seen := make(map[[4]Point]bool)
	var rotations [][4]Point

	current := cells
	for i := 0; i < 4; i++ {
		normalized := normalize(current)
		if !seen[normalized] {
			seen[normalized] = true
			rotations = append(rotations, normalized)
		}
		current = rotateCells(current)
	}

	return rotations
}

type Board struct {
	Size int
	Grid [][]byte
}

func NewBoard(size int) *Board {
	grid := make([][]byte, size)
	for i := range grid {
		grid[i] = make([]byte, size)
		for j := range grid[i] {
			grid[i][j] = '.'
		}
	}
	return &Board{
		Size: size,
		Grid: grid,
	}
}

func (b *Board) canPlace(cells [4]Point, anchorX, anchorY int) bool {
	for _, c := range cells {
		x, y := c.X+anchorX, c.Y+anchorY
		if x < 0 || x >= b.Size || y < 0 || y >= b.Size {
			return false
		}
		if b.Grid[y][x] != '.' {
			return false
		}
	}
	return true
}

func (b *Board) place(cells [4]Point, anchorX, anchorY int, letter byte) {
	for _, c := range cells {
		b.Grid[c.Y+anchorY][c.X+anchorX] = letter
	}
}

func (b *Board) remove(cells [4]Point, anchorX, anchorY int) {
	for _, c := range cells {
		b.Grid[c.Y+anchorY][c.X+anchorX] = '.'
	}
}

func (b *Board) findFirstEmpty() (int, int, bool) {
	for y := 0; y < b.Size; y++ {
		for x := 0; x < b.Size; x++ {
			if b.Grid[y][x] == '.' {
				return x, y, true
			}
		}
	}
	return 0, 0, false
}

func Solve(tetrominoes []Tetromino) *Board {
	n := len(tetrominoes)
	minSize := int(math.Ceil(math.Sqrt(float64(n * 4))))

	allRotations := make([][][4]Point, n)
	for i, t := range tetrominoes {
		allRotations[i] = getRotations(t.Cells)
	}

	for size := minSize; size <= 10; size++ {
		board := NewBoard(size)
		if backtrack(board, allRotations, 0, n) {
			return board
		}
	}

	return nil
}

func backtrack(board *Board, allRotations [][][4]Point, idx, n int) bool {
	if idx == n {
		return true
	}

	targetX, targetY, found := board.findFirstEmpty()
	if !found {
		return idx == n
	}

	letter := byte('A' + idx)

	for _, cells := range allRotations[idx] {
		for _, anchor := range cells {
			anchorX := targetX - anchor.X
			anchorY := targetY - anchor.Y

			if board.canPlace(cells, anchorX, anchorY) {
				board.place(cells, anchorX, anchorY, letter)
				if backtrack(board, allRotations, idx+1, n) {
					return true
				}
				board.remove(cells, anchorX, anchorY)
			}
		}
	}

	return false
}

func BoardToString(board *Board) string {
	result := ""
	for y := 0; y < board.Size; y++ {
		result += string(board.Grid[y])
		if y < board.Size-1 {
			result += "\n"
		}
	}
	return result
}
