package main

import "value/internal/cfl"

func main() {
	cfl.Run[cfl.ConstructionConstitutionInput, cfl.ConstructionConstitutionOutput](cfl.EvalConstructionConstitution)
}
