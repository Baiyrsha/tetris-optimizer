package main

import (
	"testing"
)

func TestRotateCells(t *testing.T) {
	cells := [4]Point{{0, 0}, {0, 1}, {0, 2}, {0, 3}}
	rotated := rotateCells(cells)
	expected := [4]Point{{0, 0}, {1, 0}, {2, 0}, {3, 0}}

	if rotated != expected {
		t.Errorf("expected %v, got %v", expected, rotated)
	}
}

func TestGetRotations(t *testing.T) {
	cells := [4]Point{{0, 0}, {0, 1}, {0, 2}, {0, 3}}
	rotations := getRotations(cells)

	if len(rotations) != 2 {
		t.Errorf("expected 2 unique rotations, got %d", len(rotations))
	}
}

func TestBoardOperations(t *testing.T) {
	board := NewBoard(4)
	if board.Size != 4 {
		t.Errorf("expected size 4, got %d", board.Size)
	}

	cells := [4]Point{{0, 0}, {1, 0}, {2, 0}, {3, 0}}
	if !board.canPlace(cells, 0, 0) {
		t.Error("expected can place")
	}

	board.place(cells, 0, 0, 'A')
	if board.Grid[0][0] != 'A' {
		t.Error("expected 'A' at position")
	}

	board.remove(cells, 0, 0)
	if board.Grid[0][0] != '.' {
		t.Error("expected '.' after remove")
	}
}

func TestBoardCanPlaceOutOfBounds(t *testing.T) {
	board := NewBoard(3)
	cells := [4]Point{{0, 0}, {1, 0}, {2, 0}, {3, 0}}

	if board.canPlace(cells, 0, 0) {
		t.Error("should not place out of bounds")
	}
}

func TestBoardCanPlaceOverlap(t *testing.T) {
	board := NewBoard(4)
	cells := [4]Point{{0, 0}, {1, 0}, {2, 0}, {3, 0}}
	board.place(cells, 0, 0, 'A')

	if board.canPlace(cells, 0, 0) {
		t.Error("should not place on occupied cell")
	}
}

func TestFindFirstEmpty(t *testing.T) {
	board := NewBoard(2)
	x, y, found := board.findFirstEmpty()
	if !found || x != 0 || y != 0 {
		t.Error("expected (0,0) to be empty")
	}

	board.Grid[0][0] = 'A'
	board.Grid[0][1] = 'B'
	board.Grid[1][0] = 'C'
	board.Grid[1][1] = 'D'
	_, _, found = board.findFirstEmpty()
	if found {
		t.Error("expected no empty cell")
	}
}

func TestSolveOneTetromino(t *testing.T) {
	tetrominoes := []Tetromino{
		{Cells: [4]Point{{0, 0}, {1, 0}, {0, 1}, {1, 1}}},
	}

	board := Solve(tetrominoes)
	if board == nil {
		t.Fatal("expected solution")
	}

	if board.Size != 2 {
		t.Errorf("expected size 2, got %d", board.Size)
	}
}

func TestSolveTwoTetrominoes(t *testing.T) {
	tetrominoes := []Tetromino{
		{Cells: [4]Point{{0, 0}, {1, 0}, {0, 1}, {1, 1}}},
		{Cells: [4]Point{{0, 0}, {1, 0}, {2, 0}, {3, 0}}},
	}

	board := Solve(tetrominoes)
	if board == nil {
		t.Fatal("expected solution")
	}
}

func TestBoardToString(t *testing.T) {
	board := NewBoard(2)
	board.Grid[0] = []byte("AB")
	board.Grid[1] = []byte("AB")

	result := BoardToString(board)
	expected := "AB\nAB"

	if result != expected {
		t.Errorf("expected %q, got %q", expected, result)
	}
}
