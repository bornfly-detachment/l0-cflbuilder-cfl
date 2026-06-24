package main

import "s-cfl/internal/cfl"

func main() { cfl.Run[cfl.ControllabilityInput](cfl.EvalControllability) }
