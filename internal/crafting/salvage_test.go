package crafting

import (
	"testing"

	"github.com/GoMudEngine/GoMud/internal/configs"
	"github.com/GoMudEngine/GoMud/internal/items"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCalcSalvageRounds(t *testing.T) {
	assert.Equal(t, 1, CalcSalvageRounds(5, 10, 5))   // 5g = 1 round (minimum)
	assert.Equal(t, 2, CalcSalvageRounds(20, 10, 5))  // 20g = 2 rounds
	assert.Equal(t, 5, CalcSalvageRounds(200, 10, 5)) // 200g = capped at 5
	assert.Equal(t, 1, CalcSalvageRounds(0, 10, 5))   // 0g = 1 round (minimum)
}

func TestRollSalvageReturnsWithMargins(t *testing.T) {
	cfg := configs.GetConfig()
	cfg.Balance.SalvageFloor = 1e-12
	configs.SetConfigForTest(t, cfg)

	returns := []items.SalvageReturn{
		{ItemTag: "raw-hide", Quantity: 2},
		{ItemTag: "sinew", Quantity: 1},
	}

	t.Run("high score recovers all units with positive normalized margins", func(t *testing.T) {
		got := RollSalvageReturnsWithMargins(returns, 1000, 100)
		require.Len(t, got, 3)
		assert.Equal(t, "raw-hide", got[0].ItemTag)
		assert.Equal(t, "raw-hide", got[1].ItemTag)
		assert.Equal(t, "sinew", got[2].ItemTag)
		for i, u := range got {
			assert.Greater(t, u.NormMargin, 0.0, "unit %d should have positive normalized margin", i)
		}
	})

	t.Run("very low score recovers zero units", func(t *testing.T) {
		got := RollSalvageReturnsWithMargins(returns, 1, 1000)
		assert.Empty(t, got)
	})

	t.Run("RollSalvageReturnsFromSpec groups recovered units by tag", func(t *testing.T) {
		got := RollSalvageReturnsFromSpec(returns, 1000, 100)
		require.Len(t, got, 2)
		assert.Equal(t, RecipeIngredient{ItemTag: "raw-hide", Quantity: 2}, got[0])
		assert.Equal(t, RecipeIngredient{ItemTag: "sinew", Quantity: 1}, got[1])
	})
}
