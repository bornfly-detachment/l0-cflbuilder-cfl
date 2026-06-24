package main

import "value/internal/cfl"

func main() {
	cfl.Run[cfl.RelevanceInput, cfl.RelevanceOutput](cfl.EvalRelevance)
}
