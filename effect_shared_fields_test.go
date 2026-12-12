package talon

// The fields shared by every effect must be readable on Effect itself, without checking which
// effect type it is, while the effect-specific props stay typed.
//
// Maintained in talon-service, see sdks/generator/codegen/go.

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const stateJSON = `{
  "createdCoupons": [],
  "createdReferrals": [],
  "effects": [
  {
    "campaignId": 244,
    "rulesetId": 73,
    "ruleIndex": 2,
    "ruleName": "Give 20% discount",
    "conditionIndex": 786,
    "effectType": "setDiscount",
    "triggeredByCoupon": 4928,
    "props": {
      "name": "20% off",
      "value": 12.5,
      "scope": "cartItems"
    }
  },
  {
    "campaignId": 245,
    "rulesetId": 74,
    "ruleIndex": 0,
    "ruleName": "Reject expired coupons",
    "effectType": "rejectCoupon",
    "props": {
      "value": "SUMMER20",
      "rejectionReason": "CouponExpired"
    }
  }
]
}`

func readEffects(t *testing.T) []Effect {
	t.Helper()

	// The same path as the response of UpdateCustomerSessionV2
	var state IntegrationStateV2
	require.NoError(t, json.Unmarshal([]byte(stateJSON), &state))
	return state.Effects
}

func TestEffectSharedFieldsAreReadableWithoutKnowingTheEffectType(t *testing.T) {
	effects := readEffects(t)
	require.Len(t, effects, 2)

	discount := effects[0]
	assert.Equal(t, int64(244), discount.GetCampaignId())
	assert.Equal(t, int64(73), discount.GetRulesetId())
	assert.Equal(t, int64(2), discount.GetRuleIndex())
	assert.Equal(t, int64(786), discount.GetConditionIndex())
	assert.Equal(t, "Give 20% discount", discount.GetRuleName())
	assert.Equal(t, "setDiscount", discount.GetEffectType())
	assert.Equal(t, int64(4928), discount.GetTriggeredByCoupon())

	rejected := effects[1]
	assert.Equal(t, int64(245), rejected.GetCampaignId())
	assert.Equal(t, int64(74), rejected.GetRulesetId())
	assert.Equal(t, int64(0), rejected.GetRuleIndex())
	assert.Equal(t, "Reject expired coupons", rejected.GetRuleName())
	assert.Equal(t, "rejectCoupon", rejected.GetEffectType())
	_, hasConditionIndex := rejected.GetConditionIndexOk()
	assert.False(t, hasConditionIndex)
	_, hasCoupon := rejected.GetTriggeredByCouponOk()
	assert.False(t, hasCoupon)
}

func TestEffectSpecificPropsStayTyped(t *testing.T) {
	effects := readEffects(t)

	discount := effects[0].EffectSetDiscount.Props
	assert.Equal(t, "20% off", discount.Name)
	assert.Equal(t, float32(12.5), discount.Value)
	assert.Equal(t, "cartItems", discount.GetScope())

	rejected := effects[1].EffectRejectCoupon.Props
	assert.Equal(t, "SUMMER20", rejected.Value)
	assert.Equal(t, "CouponExpired", rejected.RejectionReason)
}
