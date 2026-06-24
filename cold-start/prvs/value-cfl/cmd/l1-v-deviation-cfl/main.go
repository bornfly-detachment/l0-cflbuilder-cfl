package main

import "value/internal/cfl"

func main() {
	cfl.Run[cfl.DeviationInput, cfl.DeviationOutput](cfl.EvalDeviation)
}
