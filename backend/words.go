package main

import (
	"crypto/rand"
	"fmt"
	"log"
	"math"
	"math/big"
	"math/cmplx"
	"os"
	"strings"
)

type Word struct {
	function FourierFunction
	word     string
}

func artWord(word string) Word {
	return Word{
		word:     word,
		function: svgToFunc(fmt.Sprintf("../art/%s.svg", strings.ReplaceAll(strings.ToLower(word), " ", "_"))),
	}
}

func getRandomWord() Word {
	words := []Word{
		artWord("Car"),
		artWord("Glasses"),
		artWord("House"),
		artWord("Square"),
		artWord("Tree"),
		artWord("Hand"),
		artWord("Music Note"),
		artWord("Traffic Light"),
		artWord("Star"),
		artWord("Sun"),
		artWord("Ruler"),
		artWord("Mushroom"),
		artWord("Person"),
		artWord("Eye"),
	}
	wordsLen := int64(len(words))
	idx, err := rand.Int(rand.Reader, big.NewInt(wordsLen))
	if err != nil {
		panic(fmt.Errorf("failed to gen random number.....? %v", err))
	}

	w := words[int(idx.Int64())]
	log.Printf("selected = %v", w)

	return w
}

func crazy(t float64) complex128 {
	var sum complex128
	for n := 1; n <= 25; n++ {
		// positive-frequency: 1/n^2 * e^{+2πi n t}
		a := 1.0 / (float64(n) * float64(n))
		thetaPos := 2 * math.Pi * float64(n) * t
		sum += complex(a, 0) * cmplx.Exp(complex(0, thetaPos))

		// negative-frequency: (−1)^n * i / n^2 * e^{−2πi n t}
		sign := 1.0
		if n%2 != 0 {
			sign = -1.0
		}
		b := complex(0, sign/(float64(n)*float64(n)))
		thetaNeg := -2 * math.Pi * float64(n) * t
		sum += b * cmplx.Exp(complex(0, thetaNeg))
	}
	return 100 * sum
}

func svgToFunc(filename string) func(float64) complex128 {
	s, err := os.ReadFile(filename)
	if err != nil {
		panic(fmt.Errorf("failed to read SVG file %v", err))
	}

	beziers, err := ParseSVGAndCombinePaths(string(s))
	if err != nil {
		panic(err)
	}
	numBeziers := len(beziers)
	return func(u float64) complex128 {
		target := u * float64(numBeziers)
		bezierIndex := int(math.Floor(target))
		localT := target - float64(bezierIndex)
		if bezierIndex >= int(numBeziers) { // This happens when u is 1.0
			bezierIndex = int(numBeziers) - 1
			localT = 1.0
		}
		if bezierIndex < 0 {
			bezierIndex = 0
		}

		return 3 * (beziers[bezierIndex].PointAt(localT) - (100 + 100i))
	}
}
