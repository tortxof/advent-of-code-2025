package util

import (
	"context"
	"fmt"
	"image"
	"image/png"
	"os"
	"runtime"
	"sync"
)

type Image [][]byte

// Set color of pixels in a line from pointA to pointB.
func DrawLine(img *Image, pointA, pointB Point2D, color byte) {
	maxX := max(pointA.X, pointB.X)
	minX := min(pointA.X, pointB.X)
	maxY := max(pointA.Y, pointB.Y)
	minY := min(pointA.Y, pointB.Y)
	dx := pointB.X - pointA.X
	dy := pointB.Y - pointA.Y

	if dx == 0 && dy == 0 {
		(*img)[pointB.Y][pointB.X] = color
		return
	}

	if Abs(dx) >= Abs(dy) {
		for x := minX; x <= maxX; x++ {
			y := pointA.Y + (x-pointA.X)*dy/dx
			(*img)[y][x] = color
		}
	} else {
		for y := minY; y <= maxY; y++ {
			x := pointA.X + (y-pointA.Y)*dx/dy
			(*img)[y][x] = color
		}
	}
}

func FloodFill(img *Image, point Point2D) [][]bool {
	height := len(*img)
	width := len((*img)[0])

	visited := make([][]bool, height)
	for i := range visited {
		visited[i] = make([]bool, width)
	}

	queue := []Point2D{}
	queue = append(queue, point)
	visited[point.Y][point.X] = true
	target := (*img)[point.Y][point.X]

	directions := []Point2D{{0, -1}, {0, 1}, {-1, 0}, {1, 0}}

	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]

		for _, dir := range directions {
			nx := current.X + dir.X
			ny := current.Y + dir.Y

			if nx < 0 || nx >= width || ny < 0 || ny >= height {
				continue
			}

			if visited[ny][nx] {
				continue
			}

			if (*img)[ny][nx] != target {
				continue
			}

			visited[ny][nx] = true
			queue = append(queue, Point2D{X: nx, Y: ny})
		}
	}

	return visited
}

// Determine if every point in rectangle (pointA, pointB) has color in image.
func RectInArea(img *Image, pointA, pointB Point2D, color byte) bool {
	maxX := max(pointA.X, pointB.X)
	minX := min(pointA.X, pointB.X)
	maxY := max(pointA.Y, pointB.Y)
	minY := min(pointA.Y, pointB.Y)

	for _, x := range []int{minX, maxX} {
		for _, y := range []int{minY, maxY} {
			if (*img)[y][x] != color {
				return false
			}
		}
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	var wg sync.WaitGroup

	bailChan := make(chan bool, 32)
	for x := minX; x <= maxX; x++ {
		wg.Add(1)
		go func(x int) {
			defer wg.Done()
			for y := minY; y <= maxY; y++ {
				select {
				case <-ctx.Done():
					return
				default:
					if (*img)[y][x] != color {
						cancel()
						bailChan <- false
						return
					}
				}
			}
		}(x)
	}

	doneChan := make(chan struct{})
	go func() {
		wg.Wait()
		doneChan <- struct{}{}
	}()

	select {
	case <-bailChan:
		return false
	case <-doneChan:
		return true
	}
}

func DrawRectangle(img *Image, pointA, pointB Point2D, color byte) {
	maxX := max(pointA.X, pointB.X)
	minX := min(pointA.X, pointB.X)
	maxY := max(pointA.Y, pointB.Y)
	minY := min(pointA.Y, pointB.Y)

	var wg sync.WaitGroup

	numWorkers := runtime.NumCPU()
	rowsPerWorker := (maxY - minY) / numWorkers

	for w := range numWorkers {
		startY := (w * rowsPerWorker) + minY
		endY := startY + rowsPerWorker
		if w == numWorkers-1 {
			endY = maxY + 1
		}
		wg.Add(1)
		go func(startY, endY int) {
			defer wg.Done()

			for y := startY; y < endY; y++ {
				for x := minX; x <= maxX; x++ {
					(*img)[y][x] = color
				}
			}
		}(startY, endY)
	}

	wg.Wait()
}

func SavePng(img Image, path string) error {
	height := len(img)
	if height == 0 {
		return fmt.Errorf("image has 0 height")
	}
	width := len(img[0])
	if width == 0 {
		return fmt.Errorf("image has 0 width")
	}

	imgOut := image.NewGray(image.Rect(0, 0, width, height))

	var wg sync.WaitGroup
	numWorkers := runtime.NumCPU()
	rowsPerWorker := height / numWorkers
	for w := range numWorkers {
		startY := w * rowsPerWorker
		endY := startY + rowsPerWorker
		if w == numWorkers-1 {
			endY = height
		}
		wg.Add(1)
		go func(startY, endY int) {
			defer wg.Done()
			for y := startY; y < endY; y++ {
				copy(imgOut.Pix[y*imgOut.Stride:y*imgOut.Stride+width], img[y])
			}
		}(startY, endY)
	}

	wg.Wait()

	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer file.Close()

	encoder := png.Encoder{CompressionLevel: png.BestSpeed}

	return encoder.Encode(file, imgOut)
}
