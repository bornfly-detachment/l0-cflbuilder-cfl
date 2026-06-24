package main

import "value/internal/cfl"

func main() {
	cfl.Run[cfl.PatternLevelInput, cfl.PatternLevelOutput](cfl.EvalPatternLevel)
}
