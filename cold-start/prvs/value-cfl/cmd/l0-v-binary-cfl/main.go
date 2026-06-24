package main

import "value/internal/cfl"

func main() {
	cfl.Run[cfl.BinaryInput, cfl.BinaryOutput](cfl.EvalBinary)
}
