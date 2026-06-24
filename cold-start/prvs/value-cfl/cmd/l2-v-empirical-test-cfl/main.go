package main

import "value/internal/cfl"

func main() {
	cfl.Run[cfl.EmpiricalInput, cfl.EmpiricalOutput](cfl.EvalEmpirical)
}
