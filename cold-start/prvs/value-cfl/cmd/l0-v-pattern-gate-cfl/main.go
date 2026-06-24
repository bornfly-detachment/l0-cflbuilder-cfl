package main

import "value/internal/cfl"

func main() {
	cfl.Run[cfl.PatternGateInput, cfl.PatternGateOutput](cfl.EvalPatternGate)
}
