package main

import (
	"flag"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"math/rand"
	"os"
	"runtime"
	"sync"
	"time"
)

// ColorBlob represents a colored gradient source point
type ColorBlob struct {
	X, Y   float64   // Position (0-1 normalized)
	Radius float64   // Influence radius (0-1 normalized)
	Color  [3]uint8  // RGB color
	Power  float64   // Falloff power (higher = sharper edges)
}

func main() {
	width := flag.Int("w", 1920, "Image width")
	height := flag.Int("h", 1080, "Image height")
	output := flag.String("o", "gradient.png", "Output filename")
	seed := flag.Int64("seed", 0, "Random seed (0 = use current time)")
	numBlobs := flag.Int("blobs", 6, "Number of color blobs")
	preset := flag.String("preset", "", "Use preset style (use -preset list to see all)")
	flag.Parse()

	// Show available presets
	if *preset == "list" {
		fmt.Println("Available presets:")
		fmt.Println("  apple    - Apple-style pink/blue/white (like iPhone X wallpaper)")
		fmt.Println("  sunset   - Warm orange/purple/pink sunset")
		fmt.Println("  ocean    - Cool blue/teal ocean waves")
		fmt.Println("  aurora   - Northern lights green/purple/blue")
		fmt.Println("  neon     - Vibrant cyberpunk neon colors")
		fmt.Println("  forest   - Natural greens and earth tones")
		fmt.Println("  candy    - Soft pastel candy colors")
		fmt.Println("  midnight - Deep dark blues and purples")
		fmt.Println("  fire     - Intense reds/oranges/yellows")
		fmt.Println("  minimal  - Clean minimal with subtle colors")
		return
	}

	if *seed == 0 {
		*seed = time.Now().UnixNano()
	}
	rng := rand.New(rand.NewSource(*seed))

	var blobs []ColorBlob

	switch *preset {
	case "apple":
		blobs = []ColorBlob{
			{X: 0.2, Y: 0.15, Radius: 0.45, Color: [3]uint8{255, 0, 100}, Power: 1.5},
			{X: 0.9, Y: 0.1, Radius: 0.4, Color: [3]uint8{10, 35, 150}, Power: 1.8},
			{X: 0.4, Y: 0.7, Radius: 0.5, Color: [3]uint8{255, 250, 245}, Power: 1.2},
			{X: 0.75, Y: 0.85, Radius: 0.35, Color: [3]uint8{255, 100, 80}, Power: 1.6},
			{X: 0.95, Y: 0.5, Radius: 0.35, Color: [3]uint8{180, 220, 255}, Power: 1.4},
			{X: 0.0, Y: 0.9, Radius: 0.4, Color: [3]uint8{220, 235, 255}, Power: 1.5},
			{X: 0.25, Y: 0.5, Radius: 0.3, Color: [3]uint8{255, 50, 70}, Power: 2.0},
		}
	case "sunset":
		blobs = []ColorBlob{
			{X: 0.5, Y: 0.0, Radius: 0.6, Color: [3]uint8{75, 0, 130}, Power: 1.3},      // Deep purple (top)
			{X: 0.3, Y: 0.3, Radius: 0.5, Color: [3]uint8{255, 100, 150}, Power: 1.4},   // Pink
			{X: 0.7, Y: 0.4, Radius: 0.45, Color: [3]uint8{255, 60, 80}, Power: 1.5},    // Red-pink
			{X: 0.5, Y: 0.6, Radius: 0.5, Color: [3]uint8{255, 140, 50}, Power: 1.4},    // Orange
			{X: 0.2, Y: 0.85, Radius: 0.4, Color: [3]uint8{255, 200, 100}, Power: 1.3},  // Golden yellow
			{X: 0.8, Y: 0.9, Radius: 0.35, Color: [3]uint8{255, 220, 180}, Power: 1.5},  // Pale yellow
		}
	case "ocean":
		blobs = []ColorBlob{
			{X: 0.1, Y: 0.1, Radius: 0.5, Color: [3]uint8{0, 50, 120}, Power: 1.4},      // Deep ocean blue
			{X: 0.8, Y: 0.2, Radius: 0.45, Color: [3]uint8{0, 100, 180}, Power: 1.5},    // Medium blue
			{X: 0.3, Y: 0.5, Radius: 0.5, Color: [3]uint8{0, 180, 200}, Power: 1.3},     // Teal
			{X: 0.7, Y: 0.6, Radius: 0.4, Color: [3]uint8{100, 220, 255}, Power: 1.4},   // Light cyan
			{X: 0.5, Y: 0.85, Radius: 0.45, Color: [3]uint8{200, 245, 255}, Power: 1.2}, // Seafoam white
			{X: 0.9, Y: 0.9, Radius: 0.35, Color: [3]uint8{255, 255, 255}, Power: 1.5},  // White foam
		}
	case "aurora":
		blobs = []ColorBlob{
			{X: 0.2, Y: 0.1, Radius: 0.5, Color: [3]uint8{0, 20, 60}, Power: 1.3},       // Dark night sky
			{X: 0.8, Y: 0.15, Radius: 0.4, Color: [3]uint8{20, 0, 80}, Power: 1.4},      // Deep purple
			{X: 0.1, Y: 0.4, Radius: 0.45, Color: [3]uint8{0, 255, 150}, Power: 1.6},    // Bright green
			{X: 0.6, Y: 0.45, Radius: 0.4, Color: [3]uint8{100, 255, 200}, Power: 1.5},  // Cyan-green
			{X: 0.4, Y: 0.65, Radius: 0.4, Color: [3]uint8{150, 100, 255}, Power: 1.5},  // Purple
			{X: 0.85, Y: 0.7, Radius: 0.35, Color: [3]uint8{255, 100, 200}, Power: 1.6}, // Pink
			{X: 0.5, Y: 0.9, Radius: 0.5, Color: [3]uint8{10, 30, 50}, Power: 1.2},      // Dark base
		}
	case "neon":
		blobs = []ColorBlob{
			{X: 0.15, Y: 0.2, Radius: 0.4, Color: [3]uint8{255, 0, 255}, Power: 1.8},    // Magenta
			{X: 0.85, Y: 0.15, Radius: 0.4, Color: [3]uint8{0, 255, 255}, Power: 1.8},   // Cyan
			{X: 0.5, Y: 0.4, Radius: 0.35, Color: [3]uint8{255, 255, 0}, Power: 2.0},    // Yellow
			{X: 0.2, Y: 0.7, Radius: 0.4, Color: [3]uint8{0, 255, 100}, Power: 1.7},     // Neon green
			{X: 0.8, Y: 0.75, Radius: 0.4, Color: [3]uint8{255, 50, 100}, Power: 1.8},   // Hot pink
			{X: 0.5, Y: 0.9, Radius: 0.45, Color: [3]uint8{100, 0, 255}, Power: 1.6},    // Electric purple
			{X: 0.5, Y: 0.5, Radius: 0.6, Color: [3]uint8{20, 20, 40}, Power: 1.0},      // Dark center
		}
	case "forest":
		blobs = []ColorBlob{
			{X: 0.2, Y: 0.1, Radius: 0.5, Color: [3]uint8{20, 60, 30}, Power: 1.3},      // Dark forest green
			{X: 0.8, Y: 0.2, Radius: 0.4, Color: [3]uint8{60, 100, 40}, Power: 1.4},     // Medium green
			{X: 0.1, Y: 0.5, Radius: 0.45, Color: [3]uint8{100, 150, 60}, Power: 1.4},   // Leaf green
			{X: 0.7, Y: 0.55, Radius: 0.4, Color: [3]uint8{180, 200, 100}, Power: 1.5},  // Light green
			{X: 0.4, Y: 0.8, Radius: 0.4, Color: [3]uint8{140, 100, 60}, Power: 1.5},    // Brown earth
			{X: 0.9, Y: 0.85, Radius: 0.35, Color: [3]uint8{200, 180, 140}, Power: 1.4}, // Sandy beige
		}
	case "candy":
		blobs = []ColorBlob{
			{X: 0.15, Y: 0.2, Radius: 0.45, Color: [3]uint8{255, 180, 210}, Power: 1.3}, // Soft pink
			{X: 0.85, Y: 0.15, Radius: 0.4, Color: [3]uint8{180, 220, 255}, Power: 1.4}, // Baby blue
			{X: 0.3, Y: 0.5, Radius: 0.4, Color: [3]uint8{255, 230, 180}, Power: 1.3},   // Peach
			{X: 0.7, Y: 0.55, Radius: 0.45, Color: [3]uint8{200, 255, 220}, Power: 1.4}, // Mint
			{X: 0.5, Y: 0.8, Radius: 0.5, Color: [3]uint8{230, 200, 255}, Power: 1.3},   // Lavender
			{X: 0.1, Y: 0.9, Radius: 0.35, Color: [3]uint8{255, 255, 200}, Power: 1.5},  // Cream yellow
		}
	case "midnight":
		blobs = []ColorBlob{
			{X: 0.2, Y: 0.1, Radius: 0.5, Color: [3]uint8{10, 10, 40}, Power: 1.2},      // Deep navy
			{X: 0.8, Y: 0.2, Radius: 0.45, Color: [3]uint8{30, 20, 70}, Power: 1.3},     // Dark purple
			{X: 0.1, Y: 0.5, Radius: 0.4, Color: [3]uint8{50, 30, 100}, Power: 1.4},     // Purple
			{X: 0.6, Y: 0.5, Radius: 0.45, Color: [3]uint8{20, 50, 100}, Power: 1.3},    // Dark blue
			{X: 0.4, Y: 0.8, Radius: 0.4, Color: [3]uint8{80, 60, 140}, Power: 1.5},     // Medium purple
			{X: 0.9, Y: 0.85, Radius: 0.35, Color: [3]uint8{100, 80, 160}, Power: 1.4},  // Light purple accent
		}
	case "fire":
		blobs = []ColorBlob{
			{X: 0.5, Y: 0.9, Radius: 0.6, Color: [3]uint8{255, 255, 200}, Power: 1.2},   // White hot center
			{X: 0.3, Y: 0.7, Radius: 0.45, Color: [3]uint8{255, 220, 50}, Power: 1.4},   // Yellow
			{X: 0.7, Y: 0.65, Radius: 0.45, Color: [3]uint8{255, 180, 0}, Power: 1.5},   // Golden orange
			{X: 0.2, Y: 0.4, Radius: 0.5, Color: [3]uint8{255, 100, 0}, Power: 1.4},     // Orange
			{X: 0.8, Y: 0.35, Radius: 0.45, Color: [3]uint8{255, 50, 0}, Power: 1.5},    // Red-orange
			{X: 0.5, Y: 0.15, Radius: 0.5, Color: [3]uint8{180, 0, 0}, Power: 1.3},      // Deep red
			{X: 0.5, Y: 0.0, Radius: 0.4, Color: [3]uint8{60, 0, 0}, Power: 1.4},        // Dark red/black
		}
	case "minimal":
		blobs = []ColorBlob{
			{X: 0.0, Y: 0.0, Radius: 0.7, Color: [3]uint8{245, 245, 250}, Power: 1.0},   // Off-white
			{X: 1.0, Y: 1.0, Radius: 0.6, Color: [3]uint8{230, 235, 245}, Power: 1.1},   // Subtle blue-gray
			{X: 0.3, Y: 0.7, Radius: 0.4, Color: [3]uint8{240, 240, 255}, Power: 1.2},   // Very light blue
		}
	default:
		blobs = generateRandomBlobs(rng, *numBlobs)
	}

	fmt.Printf("Generating %dx%d image with %d blobs (seed: %d)\n", *width, *height, len(blobs), *seed)

	img := generateImage(*width, *height, blobs)

	f, err := os.Create(*output)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error creating file: %v\n", err)
		os.Exit(1)
	}
	defer f.Close()

	if err := png.Encode(f, img); err != nil {
		fmt.Fprintf(os.Stderr, "Error encoding PNG: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Saved to %s\n", *output)
}

func generateRandomBlobs(rng *rand.Rand, count int) []ColorBlob {
	// Vibrant color palette - pairs that work well together
	palettes := [][][3]uint8{
		// Warm sunset
		{{255, 50, 100}, {255, 150, 50}, {255, 220, 180}, {180, 50, 120}},
		// Cool ocean
		{{20, 80, 200}, {80, 200, 255}, {255, 255, 255}, {20, 150, 180}},
		// Tropical
		{{255, 100, 150}, {50, 200, 150}, {255, 220, 100}, {255, 255, 255}},
		// Purple dream
		{{180, 50, 255}, {255, 100, 200}, {100, 150, 255}, {255, 230, 255}},
		// Fire & ice
		{{255, 50, 50}, {255, 150, 50}, {50, 150, 255}, {255, 255, 255}},
	}

	// Pick a random palette
	palette := palettes[rng.Intn(len(palettes))]

	blobs := make([]ColorBlob, count)
	for i := 0; i < count; i++ {
		// Distribute blobs more evenly across the image
		// Use grid-based positioning with randomness
		gridX := float64(i%3) / 3.0
		gridY := float64(i/3) / 3.0
		blobs[i] = ColorBlob{
			X:      gridX + rng.Float64()*0.4,
			Y:      gridY + rng.Float64()*0.5,
			Radius: 0.3 + rng.Float64()*0.3,
			Color:  palette[i%len(palette)],
			Power:  1.2 + rng.Float64()*0.8,
		}
	}
	return blobs
}

func generateImage(width, height int, blobs []ColorBlob) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, width, height))

	numWorkers := runtime.NumCPU()
	var wg sync.WaitGroup
	rowsPerWorker := height / numWorkers

	for w := 0; w < numWorkers; w++ {
		startY := w * rowsPerWorker
		endY := startY + rowsPerWorker
		if w == numWorkers-1 {
			endY = height
		}

		wg.Add(1)
		go func(startY, endY int) {
			defer wg.Done()
			for y := startY; y < endY; y++ {
				for x := 0; x < width; x++ {
					c := computePixel(float64(x)/float64(width), float64(y)/float64(height), blobs)
					img.SetRGBA(x, y, c)
				}
			}
		}(startY, endY)
	}

	wg.Wait()
	return img
}

func computePixel(x, y float64, blobs []ColorBlob) color.RGBA {
	var totalWeight float64
	var r, g, b float64

	for _, blob := range blobs {
		dx := x - blob.X
		dy := y - blob.Y
		dist := math.Sqrt(dx*dx + dy*dy)

		// Normalized distance
		normDist := dist / blob.Radius

		// Gaussian-like smooth falloff - no hard edges
		// exp(-k*x^2) produces smooth bell curve
		weight := math.Exp(-blob.Power * normDist * normDist)

		if weight > 0.0001 {
			totalWeight += weight
			r += weight * float64(blob.Color[0])
			g += weight * float64(blob.Color[1])
			b += weight * float64(blob.Color[2])
		}
	}

	if totalWeight > 0 {
		r /= totalWeight
		g /= totalWeight
		b /= totalWeight
	} else {
		// Default background color (soft white/gray)
		r, g, b = 240, 240, 245
	}

	return color.RGBA{
		R: uint8(clamp(r, 0, 255)),
		G: uint8(clamp(g, 0, 255)),
		B: uint8(clamp(b, 0, 255)),
		A: 255,
	}
}

func clamp(v, min, max float64) float64 {
	if v < min {
		return min
	}
	if v > max {
		return max
	}
	return v
}
