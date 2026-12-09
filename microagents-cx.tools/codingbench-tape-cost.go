package main

import (
	"fmt"

	modelbackend "github.com/skycoin/skycoin-cx-agents/modelbackend-go"
)

// tapeCostUSD is the cost of the model rounds of a tape, priced by the
// model each reply names, else fallback. A round with no usage costs
// nothing, and a round whose model has no price is an error.
func tapeCostUSD(rounds []tapeRound, fallback string) (float64, error) {
	var total float64
	for _, r := range rounds {
		if !r.usage {
			continue
		}
		model := r.model
		if model == "" {
			model = fallback
		}
		price, found := modelbackend.PriceFind(model)
		if !found {
			return total, fmt.Errorf("no price for model %q", model)
		}
		total += modelbackend.CostUSD(price, modelbackend.Usage{TokensIn: int64(r.tokensIn), TokensOut: int64(r.tokensOut), TokensCacheRead: int64(r.tokensCacheRead), TokensCacheWrite: int64(r.tokensCacheWrite)})
	}
	return total, nil
}
