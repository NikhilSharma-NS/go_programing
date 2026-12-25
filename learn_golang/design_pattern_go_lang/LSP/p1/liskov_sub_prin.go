package main

import "fmt"

type person interface {
	getName() string
}

type human struct {
	name string
}

func (h human) getName() string {
	return h.name
}

type student struct {
	human
	marks float64
}

type teacher struct {
	human
	salary float64
}

type printer struct {
}

func (printer) info(person person) {
	fmt.Println("Name is", person.getName())
}

func main() {

	h := human{name: "Bob"}
	h1 := human{name: "Tom"}
	h2 := human{name: "sam"}

	student := student{human: h, marks: 10}

	teacher := teacher{human: h1, salary: 1000}

	p := printer{}

	p.info(student)
	p.info(teacher)
	p.info(h2)

}
