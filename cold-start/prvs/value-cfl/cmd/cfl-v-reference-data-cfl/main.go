package main

import "value/internal/cfl"

func main() {
	cfl.Run[cfl.ReferenceDataInput, cfl.ReferenceDataOutput](cfl.EvalReferenceData)
}
