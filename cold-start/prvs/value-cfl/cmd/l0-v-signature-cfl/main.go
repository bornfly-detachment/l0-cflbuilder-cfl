package main

import "value/internal/cfl"

func main() {
	cfl.Run[cfl.SignatureInput, cfl.SignatureOutput](cfl.EvalSignature)
}
