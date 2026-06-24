package main

import "value/internal/cfl"

func main() {
	cfl.Run[cfl.IdentityInput, cfl.IdentityOutput](cfl.EvalIdentityDynamic)
}
