package main

import "value/internal/cfl"

func main() {
	cfl.Run[cfl.HumanInput, cfl.HumanOutput](cfl.EvalHumanValidate)
}
