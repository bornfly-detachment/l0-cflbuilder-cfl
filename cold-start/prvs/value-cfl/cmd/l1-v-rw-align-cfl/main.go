package main

import "value/internal/cfl"

func main() {
	cfl.Run[cfl.AlignInput, cfl.AlignOutput](cfl.EvalAlign)
}
