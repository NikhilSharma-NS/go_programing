package main

import (
	"fmt"
	"math"
)

type circle struct {
	radius float32
}

type square struct {
	length float32
}

func (c circle) area() {
	fmt.Println("Area of Circle is", math.Pi*c.radius)
}

func (s square) area() {
	fmt.Println("Area of Circle is", s.length*s.length)
}

func main() {
	circle := circle{radius: 5}
	square := square{length: 4}

	circle.area()
	square.area()

}
