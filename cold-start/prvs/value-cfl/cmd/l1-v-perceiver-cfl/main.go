package main

import "value/internal/cfl"

func main() {
	cfl.Run[cfl.PerceiverInput, cfl.PerceiverOutput](cfl.EvalPerceiver)
}
