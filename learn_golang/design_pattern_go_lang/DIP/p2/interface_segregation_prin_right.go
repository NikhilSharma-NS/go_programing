package main

import "fmt"

type shape interface {
	area() float64
}

type snapewithvolume interface {
	shape
	volume() float64
}

func areaSum(shapes ...shape) float64 {
	var sum float64

	for _, s := range shapes {
		sum += s.area()
	}

	return sum
}

func arevolumeSum(shapes ...snapewithvolume) float64 {
	var sum float64

	for _, s := range shapes {
		sum += s.area() + s.volume()
	}

	return sum
}

type square struct {
	lenth float64
}

func (s square) area() float64 {
	return s.lenth * s.lenth

}

type cube struct {
	length float64
}

func (c cube) area() float64 {
	return 6.0 * c.length * c.length

}

func (c cube) volume() float64 {
	return c.length * c.length * c.length
}

func main() {
	s := square{lenth: 4}

	c := cube{length: 2}

	fmt.Println(areaSum(s, c))

	fmt.Println(arevolumeSum(c))
}
