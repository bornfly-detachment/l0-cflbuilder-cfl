package main

import "r-cfl/internal/cfl"

func main() { cfl.Run[cfl.StatisticalInput](cfl.EvalStatisticalLaw) }
