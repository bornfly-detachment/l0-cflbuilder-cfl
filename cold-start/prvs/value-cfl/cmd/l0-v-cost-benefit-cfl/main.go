package main

import "value/internal/cfl"

func main() {
	cfl.Run[cfl.CostBenefitInput, cfl.CostBenefitOutput](cfl.EvalCostBenefit)
}
