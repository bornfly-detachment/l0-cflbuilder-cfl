package main

import "r-cfl/internal/cfl"

func main() { cfl.Run[cfl.SpatialInput](cfl.EvalSpatialEmbed) }
