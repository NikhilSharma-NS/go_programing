package main

import (
	"fmt"
	"math"
)

type shape interface {
	area() float32
}

type circle struct {
	radius float32
}

type square struct {
	length float32
}

func (c circle) area() float32 {
	return float32(math.Pi * c.radius * c.radius)
}

func (s square) area() float32 {
	return float32(s.length * s.length)
}

type calculator struct{}

// func (c calculator) sumArea(shapes ...interface{}) float32 {
// 	var sum float32

// 	for _, shape := range shapes {
// 		switch shape.(type) {
// 		case circle:
// 			r := shape.(circle).radius
// 			sum += math.Pi * r * r

// 		case square:
// 			l := shape.(square).length
// 			sum += l * l
// 		}
// 	}
// 	return sum
// }

func (c calculator) sumArea(shapes ...shape) float32 {
	var sum float32

	for _, shape := range shapes {

		sum += shape.area()
	}
	return sum
}

func main() {
	c := circle{radius: 2}
	s := square{length: 3}

	c1 := calculator{}
	fmt.Println("c1.sumArea(c)", c1.sumArea(c))
	fmt.Println("c1.sumArea(s)", c1.sumArea(s))
}
