package main

import "value/internal/cfl"

func main() {
	cfl.Run[cfl.RewardConstitutionInput, cfl.RewardConstitutionOutput](cfl.EvalRewardConstitution)
}
