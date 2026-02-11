package main

import "fmt"

func circumference(jariJari float32, pi float32) float32 {
	return 2 * pi * jariJari
}

func area(jariJari float32, pi float32) float32 {
	return pi * jariJari * jariJari
}
func main() {
	var jariJari float32 = 40
	fmt.Printf("%s", fmt.Sprintf("Keliling lingkaran dengan jari-jari %.1f adalah %.1f \n", jariJari, circumference(jariJari, 3.14)))
	fmt.Printf("%s", fmt.Sprintf("Luas lingkaran dengan jari-jari %.1f adalah %.1f \n", jariJari, area(jariJari, 3.14)))
}
