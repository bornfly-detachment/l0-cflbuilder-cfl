package main

import "value/internal/cfl"

func main() {
	cfl.Run[cfl.RankInput, cfl.RankOutput](cfl.EvalRank)
}
