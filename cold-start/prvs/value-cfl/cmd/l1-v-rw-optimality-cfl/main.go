package main

import "value/internal/cfl"

func main() {
	cfl.Run[cfl.OptimalityInput, cfl.OptimalityOutput](cfl.EvalOptimality)
}
