package main

import "value/internal/cfl"

func main() {
	cfl.Run[cfl.TestExecutionInput, cfl.TestExecutionOutput](cfl.EvalTestExecution)
}
