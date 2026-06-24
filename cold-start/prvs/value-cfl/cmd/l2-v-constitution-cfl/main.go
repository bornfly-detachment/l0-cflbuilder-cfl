package main

import "value/internal/cfl"

func main() {
	cfl.Run[cfl.L2ConstitutionInput, cfl.L2ConstitutionOutput](cfl.EvalL2Constitution)
}
