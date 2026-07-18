package main

import (
	"bufio"
	"fmt"
	"os"
	"sort"
	"strings"
)

type Point struct {
	X, Y int
}

type Tetromino struct {
	Cells  [4]Point
	Width  int
	Height int
}

func ParseFile(filename string) ([]Tetromino, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, fmt.Errorf("ERROR")
	}
	defer file.Close()

	var blocks []string
	scanner := bufio.NewScanner(file)
	var current strings.Builder

	for scanner.Scan() {
		line := strings.TrimRight(scanner.Text(), "\r")

		if line == "" {
			if current.Len() > 0 {
				blocks = append(blocks, current.String())
				current.Reset()
			}
			continue
		}

		if current.Len() > 0 {
			current.WriteString("\n")
		}
		current.WriteString(line)
	}

	if current.Len() > 0 {
		blocks = append(blocks, current.String())
	}

	if len(blocks) == 0 {
		return nil, fmt.Errorf("ERROR")
	}

	var tetrominoes []Tetromino
	for _, block := range blocks {
		t, err := parseBlock(block)
		if err != nil {
			return nil, fmt.Errorf("ERROR")
		}
		tetrominoes = append(tetrominoes, t)
	}

	return tetrominoes, nil
}

func parseBlock(block string) (Tetromino, error) {
	lines := strings.Split(block, "\n")

	if len(lines) != 4 {
		return Tetromino{}, fmt.Errorf("invalid block")
	}

	var cells [4]Point
	count := 0

	for y, line := range lines {
		if len(line) != 4 {
			return Tetromino{}, fmt.Errorf("invalid line length")
		}

		for x, ch := range line {
			if ch == '#' {
				if count >= 4 {
					return Tetromino{}, fmt.Errorf("too many cells")
				}
				cells[count] = Point{X: x, Y: y}
				count++
			} else if ch != '.' {
				return Tetromino{}, fmt.Errorf("invalid character")
			}
		}
	}

	if count != 4 {
		return Tetromino{}, fmt.Errorf("wrong number of cells")
	}

	if !isValidTetromino(cells) {
		return Tetromino{}, fmt.Errorf("not a valid tetromino")
	}

	normalized := normalize(cells)

	return Tetromino{
		Cells:  normalized,
		Width:  0,
		Height: 0,
	}, nil
}

func isValidTetromino(cells [4]Point) bool {
	visited := make(map[Point]bool)
	queue := []Point{cells[0]}
	visited[cells[0]] = true

	dirs := []Point{{0, 1}, {0, -1}, {1, 0}, {-1, 0}}

	for len(queue) > 0 {
		curr := queue[0]
		queue = queue[1:]

		for _, d := range dirs {
			np := Point{curr.X + d.X, curr.Y + d.Y}
			if !visited[np] {
				for _, c := range cells {
					if c == np {
						visited[np] = true
						queue = append(queue, np)
						break
					}
				}
			}
		}
	}

	return len(visited) == 4
}

func normalize(cells [4]Point) [4]Point {
	minX, minY := cells[0].X, cells[0].Y
	for i := 1; i < 4; i++ {
		if cells[i].X < minX {
			minX = cells[i].X
		}
		if cells[i].Y < minY {
			minY = cells[i].Y
		}
	}

	result := [4]Point{
		{X: cells[0].X - minX, Y: cells[0].Y - minY},
		{X: cells[1].X - minX, Y: cells[1].Y - minY},
		{X: cells[2].X - minX, Y: cells[2].Y - minY},
		{X: cells[3].X - minX, Y: cells[3].Y - minY},
	}

	sort.Slice(result[:], func(i, j int) bool {
		if result[i].Y == result[j].Y {
			return result[i].X < result[j].X
		}
		return result[i].Y < result[j].Y
	})

	return result
}
