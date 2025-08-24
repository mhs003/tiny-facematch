package main

import (
	"fmt"
	"math"
	"os"
	"strconv"

	"github.com/Kagami/go-face"
)

func distance(a, b face.Descriptor) float64 {
	var sum float64
	for i := range a {
		diff := a[i] - b[i]
		sum += float64(diff * diff)
	}
	return math.Sqrt(sum)
}

func NormalizeTo01(value int64) float64 {
	if value < 0 {
		value = 0
	} else if value > 100 {
		value = 100
	}
	return float64(value) / 100.0
}

func DenormalizeTo100(value float64) int {
	if value < 0 {
		value = 0
	} else if value > 1 {
		value = 1
	}
	return int(value * 100)
}

func main() {
	if len(os.Args) < 3 {
		fmt.Println("Usage: tiny-facematch <image1.jpg> <image2.jpg> [distance]")
		os.Exit(1)
	}

	var min_distance int64 = 60

	if len(os.Args) > 3 {
		convDist, err := strconv.ParseInt(os.Args[3], 10, 64)
		if err != nil {
			fmt.Println("Distance should be number")
			return
		}

		min_distance = convDist

		if min_distance > 100 || min_distance < 0 {
			fmt.Println("Distance should not be greater than 100 or less than 0")
			return
		}
	}

	modelDir := "./models"

	rec, err := face.NewRecognizer(modelDir)
	if err != nil {
		fmt.Printf("Cannot initialize recognizer: %v\n", err)
		return
	}
	defer rec.Close()

	img1 := os.Args[1]
	img2 := os.Args[2]

	descs1, err := rec.RecognizeFile(img1)
	if err != nil {
		fmt.Printf("Cannot recognize %s: %v\n", img1, err)
		return
	}
	if len(descs1) == 0 {
		fmt.Printf("No faces found in %s\n", img1)
		return
	}

	descs2, err := rec.RecognizeFile(img2)
	if err != nil {
		fmt.Printf("Cannot recognize %s: %v\n", img2, err)
		return
	}
	if len(descs2) == 0 {
		fmt.Printf("No faces found in %s\n", img2)
		return
	}

	dist := distance(descs1[0].Descriptor, descs2[0].Descriptor)

	fmt.Printf("Minimum Distance Boundary: %d\n", min_distance)
	fmt.Printf("Detected Distance: %d\n", DenormalizeTo100(dist))
	if dist < NormalizeTo01(min_distance) {
		fmt.Println("✅ Faces match (likely same person)")
	} else {
		fmt.Println("❌ Faces do NOT match")
	}
}
