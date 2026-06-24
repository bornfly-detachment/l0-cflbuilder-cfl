package main

import "value/internal/cfl"

func main() {
	cfl.Run[cfl.CorrectnessInput, cfl.CorrectnessOutput](cfl.EvalCorrectness)
}
