package main

import "fmt"

func sum(s ...float64) float64 {
	sum := 0.0
	for _, num := range s {
		sum += num
	}

	return sum
}

func sub(s ...float64) float64 {
	sub := 0.0
	for _, num := range s {
		sub -= num
	}

	return sub
}

func mult(m ...float64) float64 {
	mult := 1.0
	for _, num := range m {
		mult = num * mult
	}

	return mult
}

func div(D float64, d float64) float64 {
	return D / d
}

func main() {
	fmt.Println(sum(1, 2, 3))
	fmt.Println(sub(1, 2, 3))
	fmt.Println(mult(2, 3, 4))
	fmt.Println(div(15, 20))
}
