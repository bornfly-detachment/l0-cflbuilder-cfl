package main

import "value/internal/cfl"

func main() {
	cfl.Run[cfl.OpportunityInput, cfl.OpportunityOutput](cfl.EvalOpportunity)
}
