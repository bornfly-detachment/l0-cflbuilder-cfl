package main

import "value/internal/cfl"

func main() {
	cfl.Run[cfl.EvaluatorInput, cfl.EvaluatorOutput](cfl.EvalEvaluator)
}
