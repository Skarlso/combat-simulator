package components

import (
	"slices"
	"testing"

	"github.com/skarlso/combat-simulator/internal/engine"
	"github.com/skarlso/combat-simulator/internal/models"
	"github.com/skarlso/combat-simulator/internal/simulation"
)

func TestMatchingFiltersByOutcomeAndDeathMove(t *testing.T) {
	cl := &CombatLog{Result: &simulation.SimulationResult{CombatOutcomes: []*engine.CombatOutcome{
		run(true),
		run(true, "Risk It All", "Risk It All"),
		run(false, "Risk It All", "Blaze of Glory"),
		run(false, "Avoid Death"),
	}}}

	cases := []struct {
		filter, deathMove string
		want              []int
	}{
		{"", "", []int{0, 1, 2, 3}},
		{"", "Risk It All", []int{1, 2}},
		{"", "Blaze of Glory", []int{2}},
		{filterPlayerWins, "Risk It All", []int{1}},
		{filterEnemyWins, "Avoid Death", []int{3}},
		{filterPlayerWins, "Avoid Death", nil},
	}
	for _, c := range cases {
		if got := cl.matching(c.filter, c.deathMove); !slices.Equal(got, c.want) {
			t.Errorf("matching(%q, %q) = %v, want %v", c.filter, c.deathMove, got, c.want)
		}
	}
}

func TestMatchingCountsDeathMovesAgainForANewResult(t *testing.T) {
	cl := &CombatLog{Result: &simulation.SimulationResult{CombatOutcomes: []*engine.CombatOutcome{run(true, "Risk It All")}}}
	cl.matching("", "Risk It All")

	cl.Result = &simulation.SimulationResult{CombatOutcomes: []*engine.CombatOutcome{run(true), run(true, "Avoid Death")}}
	if got := cl.matching("", "Risk It All"); got != nil {
		t.Errorf("runs with Risk It All = %v, want none in the new result", got)
	}
	if got := cl.matching("", "Avoid Death"); !slices.Equal(got, []int{1}) {
		t.Errorf("runs with Avoid Death = %v, want [1]", got)
	}
}

func TestDeathMoveSummary(t *testing.T) {
	cases := []struct {
		moves map[string]int
		want  string
	}{
		{nil, ""},
		{map[string]int{"Blaze of Glory": 1}, "Blaze of Glory"},
		{map[string]int{"Blaze of Glory": 1, "Risk It All": 2}, "Risk It All ×2, Blaze of Glory"},
	}
	for _, c := range cases {
		if got := deathMoveSummary(c.moves); got != c.want {
			t.Errorf("deathMoveSummary(%v) = %q, want %q", c.moves, got, c.want)
		}
	}
}

// run is a combat the players or the enemies won, with an attack and then the given death moves
func run(playersWon bool, deathMoves ...string) *engine.CombatOutcome {
	outcome := &engine.CombatOutcome{PlayerVictory: playersWon, EnemyVictory: !playersWon}
	outcome.ActionHistory = append(outcome.ActionHistory, models.ActionRecord{ActionType: models.ActionAttack})
	for _, move := range deathMoves {
		outcome.ActionHistory = append(outcome.ActionHistory, models.ActionRecord{ActionType: models.ActionDeathMove, FeatureName: move})
	}
	return outcome
}
