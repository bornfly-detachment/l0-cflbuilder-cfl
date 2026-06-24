package main

import "value/internal/cfl"

func main() {
	cfl.Run[cfl.BudgetInput, cfl.BudgetOutput](cfl.EvalBudget)
}
