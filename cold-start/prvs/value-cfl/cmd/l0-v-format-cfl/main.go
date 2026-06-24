package main

import "value/internal/cfl"

func main() {
	cfl.Run[cfl.FormatInput, cfl.FormatOutput](cfl.EvalFormat)
}
