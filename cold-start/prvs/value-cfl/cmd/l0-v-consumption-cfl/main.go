package main

import "value/internal/cfl"

func main() {
	cfl.Run[cfl.ConsumptionInput, cfl.ConsumptionOutput](cfl.EvalConsumption)
}
