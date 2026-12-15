package main

import (
	"flag"
	"fmt"
	"image/color"
	"log"
	"math/rand"
	"os"
	"sync"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
)

type Forest struct {
	width, height int
	trees         []bool
}

func NewForest(width, height int, density float64, seed int64) *Forest {
	totalCells := width * height
	trees := make([]bool, totalCells)

	treesCount := int(float64(totalCells) * density)
	positions := rand.New(rand.NewSource(seed)).Perm(totalCells)[:treesCount]
	for _, pos := range positions {
		trees[pos] = true
	}

	return &Forest{
		width:  width,
		height: height,
		trees:  trees,
	}
}

func (f *Forest) SimulateFire(r *rand.Rand) ([]bool, [][]int) {
	burned := make([]bool, len(f.trees))
	var strikePos int = -1
	for {
		pos := r.Intn(len(f.trees))
		if f.trees[pos] {
			strikePos = pos
			break
		}
	}

	queue := []int{strikePos}
	burned[strikePos] = true
	steps := [][]int{{strikePos}}

	for len(queue) > 0 {
		var nextQueue []int
		var stepBurned []int

		for _, cur := range queue {
			x := cur % f.width
			y := cur / f.width

			dirs := [][2]int{
				{x - 1, y}, {x + 1, y}, {x, y - 1}, {x, y + 1},
			}

			for _, d := range dirs {
				nx, ny := d[0], d[1]
				if nx >= 0 && nx < f.width && ny >= 0 && ny < f.height {
					ni := ny*f.width + nx
					if f.trees[ni] && !burned[ni] {
						burned[ni] = true
						stepBurned = append(stepBurned, ni)
						nextQueue = append(nextQueue, ni)
					}
				}
			}
		}

		if len(stepBurned) > 0 {
			steps = append(steps, stepBurned)
		}
		queue = nextQueue
	}

	return burned, steps
}

func runSimulations(width, height int, density float64, runs int) float64 {
	seed := time.Now().UnixNano()
	forest := NewForest(width, height, density, seed)
	burnedChan := make(chan int, runs)

	var wg sync.WaitGroup
	wg.Add(runs)
	for i := 0; i < runs; i++ {
		go func(i int) {
			defer wg.Done()
			r := rand.New(rand.NewSource(seed + int64(i)))
			burned, _ := forest.SimulateFire(r)
			count := 0
			for _, b := range burned {
				if b {
					count++
				}
			}
			burnedChan <- count
		}(i)
	}

	wg.Wait()
	close(burnedChan)

	totalBurned := 0
	for burned := range burnedChan {
		totalBurned += burned
	}

	totalTrees := int(float64(width*height) * density)
	avgBurned := float64(totalBurned) / float64(runs)
	avgSurvivors := float64(totalTrees) - avgBurned
	return avgSurvivors
}

type Game struct {
	forest   *Forest
	burned   []bool
	steps    [][]int
	step     int
	cellSize int
	tick     int
	delay    int
	running  bool
}

func (g *Game) Update() error {
	if g.running && g.step < len(g.steps) {
		if g.tick%g.delay == 0 {
			for _, idx := range g.steps[g.step] {
				g.burned[idx] = true
			}
			g.step++
		}
		g.tick++
	}
	return nil
}

func (g *Game) Draw(screen *ebiten.Image) {
	for y := 0; y < g.forest.height; y++ {
		for x := 0; x < g.forest.width; x++ {
			idx := y*g.forest.width + x
			var clr color.Color
			if g.forest.trees[idx] {
				if g.burned[idx] {
					clr = color.RGBA{255, 0, 0, 255}
				} else {
					clr = color.RGBA{15, 122, 15, 255}
				}
			} else {
				clr = color.RGBA{51, 25, 25, 255}
			}
			x0 := x * g.cellSize
			y0 := y * g.cellSize
			ebitenutil.DrawRect(screen, float64(x0), float64(y0), float64(g.cellSize), float64(g.cellSize), clr)
		}
	}
	ebitenutil.DebugPrint(screen, "Fire Simulation - Optimal Density")
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return g.forest.width * g.cellSize, g.forest.height * g.cellSize
}

func main() {
	width := flag.Int("x", 300, "Forest width")
	height := flag.Int("y", 200, "Forest height")
	step := flag.Float64("step", 1, "Density step in percent")
	runs := flag.Int("runs", 100, "Number of simulations per density")
	animate := flag.Bool("animate", false, "Visualize optimal density with animation")
	cellSizeFlag := flag.Int("cell", 4, "Cell size in pixels (optional)")
	outFile := flag.String("out", "results.plot", "Output file for simulation data")
	flag.Parse()

	f, err := os.Create(*outFile)
	if err != nil {
		log.Fatalf("Failed to create file: %v", err)
	}
	defer f.Close()

	fmt.Fprintf(f, "# Density\tAvgSurvivors\n")

	bestDensity := 0.0
	bestSurvivors := -1.0
	bestPercent := 0.0
	for d := *step; d <= 100.0; d += *step {
		density := d / 100.0
		survivors := runSimulations(*width, *height, density, *runs)
		survivalPercent := (survivors / (float64(*width**height) * density)) * 100

		fmt.Printf("Density: %.0f%% -> Avg. surviving trees: %.2f (%.1f%% survived)\n", d, survivors, survivalPercent)
		fmt.Fprintf(f, "%.2f\t%.2f\n", density*100, survivors)

		if survivors > bestSurvivors {
			bestSurvivors = survivors
			bestDensity = density
			bestPercent = survivalPercent
		}
	}

	fmt.Printf("\nOptimal forest density: %.0f%% with avg. surviving trees: %.2f\n (%.1f%% survived)\n", bestDensity*100, bestSurvivors, bestPercent)

	if *animate {
		seed := time.Now().UnixNano()
		forest := NewForest(*width, *height, bestDensity, seed)
		r := rand.New(rand.NewSource(seed))
		burned := make([]bool, len(forest.trees))
		_, steps := forest.SimulateFire(r)

		cellSize := *cellSizeFlag
		if cellSize <= 0 {
			maxSize := 800
			scaleX := float64(maxSize) / float64(*width)
			scaleY := float64(maxSize) / float64(*height)
			scale := scaleX
			if scaleY < scaleX {
				scale = scaleY
			}
			cellSize = int(scale)
			if cellSize < 1 {
				cellSize = 1
			}
		}
		game := &Game{
			forest:   forest,
			burned:   burned,
			steps:    steps,
			cellSize: cellSize,
			delay:    2,
			running:  true,
		}

		ebiten.SetWindowSize(forest.width*cellSize, forest.height*cellSize)
		ebiten.SetWindowTitle("Forest Fire Simulation - Optimal Density")
		if err := ebiten.RunGame(game); err != nil {
			panic(err)
		}
	}
}
