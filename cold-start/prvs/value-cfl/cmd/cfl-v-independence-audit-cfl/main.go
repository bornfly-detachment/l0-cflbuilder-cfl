package main

import "value/internal/cfl"

func main() {
	cfl.Run[cfl.IndependenceInput, cfl.IndependenceOutput](cfl.EvalIndependenceAudit)
}
