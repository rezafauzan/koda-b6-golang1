package main

import "fmt"

func main() {
	var jariJari float32 = 40
	var pi float32 = 3.14

	var keliling = 2 * pi * jariJari
	var luas = pi * jariJari * jariJari

	fmt.Printf("%s", fmt.Sprintf("Keliling lingkaran dengan jari-jari %.1f adalah %.1f \n", jariJari, keliling))
	fmt.Printf("%s", fmt.Sprintf("Luas lingkaran dengan jari-jari %.1f adalah %.1f \n", jariJari, luas))
}
