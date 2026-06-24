package main

import "value/internal/cfl"

func main() {
	cfl.Run[cfl.InfoInput, cfl.InfoOutput](cfl.EvalInfo)
}
