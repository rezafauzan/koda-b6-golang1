package main

import "fmt"

func circumference(jariJari float64, pi float64) float64 {
	return 2 * pi * jariJari
}

func area(jariJari float64, pi float64) float64 {
	return pi * jariJari * jariJari
}
func main() {
	var jariJari float64 = 40
	fmt.Printf("%s", fmt.Sprintf("Keliling lingkaran dengan jari-jari %.1f adalah %.1f \n", jariJari, circumference(jariJari, 3.14)))
	fmt.Printf("%s", fmt.Sprintf("Luas lingkaran dengan jari-jari %.1f adalah %.1f \n", jariJari, area(jariJari, 3.14)))
}
