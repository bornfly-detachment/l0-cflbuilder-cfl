package main

import "value/internal/cfl"

func main() {
	cfl.Run[cfl.HashInput, cfl.HashOutput](cfl.EvalHash)
}
