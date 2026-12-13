package talon

// The fields shared by every effect must be readable on Effect itself, without checking which
// effect type it is, while the effect-specific props stay typed.
//
// Maintained in talon-service, see sdks/generator/codegen/go.

import (
	"encoding/json"
	"reflect"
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

const otherTypesStateJSON = `{
  "createdCoupons": [],
  "createdReferrals": [],
  "effects": [
    {
      "campaignId": 246, "rulesetId": 75, "ruleIndex": 1, "ruleName": "Custom effect",
      "effectType": "customEffect",
      "props": {"effectId": 12, "name": "my_effect", "payload": {"key": "value"}}
    },
    {
      "campaignId": 247, "rulesetId": 76, "ruleIndex": 3, "ruleName": "Roll back coupon",
      "effectType": "rollbackCoupon",
      "props": {"value": "SUMMER20"}
    }
  ]
}`

func readEffectsFrom(t *testing.T, stateJSON string) []Effect {
	t.Helper()

	// The same path as the response of UpdateCustomerSessionV2
	var state IntegrationStateV2
	require.NoError(t, json.Unmarshal([]byte(stateJSON), &state))
	return state.Effects
}

func readEffects(t *testing.T) []Effect {
	t.Helper()
	return readEffectsFrom(t, stateJSON)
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

func TestEffectBuiltInCodeExposesSharedFields(t *testing.T) {
	discount := readEffects(t)[0].EffectSetDiscount

	effect := Effect{EffectSetDiscount: discount}

	assert.Equal(t, int64(244), effect.GetCampaignId())
	assert.Equal(t, "Give 20% discount", effect.GetRuleName())
	assert.Equal(t, int64(786), effect.GetConditionIndex())
}

func TestEffectSharedFieldsFollowChangesMadeOnTheTypedEffect(t *testing.T) {
	discount := readEffects(t)[0].EffectSetDiscount
	effect := EffectSetDiscountAsEffect(discount)
	require.Equal(t, int64(244), effect.GetCampaignId())

	discount.CampaignId = 5
	discount.RuleName = "Renamed"

	assert.Equal(t, int64(5), effect.GetCampaignId())
	assert.Equal(t, "Renamed", effect.GetRuleName())
}

// ---- Regression guards: behaviour that must survive any refactor of the shared getters ----

func TestEffectSharedFieldsForEveryEffectTypeInTheSample(t *testing.T) {
	effects := append(readEffects(t), readEffectsFrom(t, otherTypesStateJSON)...)
	require.Len(t, effects, 4)

	campaignIds := []int64{244, 245, 246, 247}
	effectTypes := []string{"setDiscount", "rejectCoupon", "customEffect", "rollbackCoupon"}
	ruleNames := []string{"Give 20% discount", "Reject expired coupons", "Custom effect", "Roll back coupon"}
	for i, effect := range effects {
		assert.Equal(t, campaignIds[i], effect.GetCampaignId(), effectTypes[i])
		assert.Equal(t, ruleNames[i], effect.GetRuleName(), effectTypes[i])
		assert.Equal(t, effectTypes[i], effect.GetEffectType(), effectTypes[i])
	}
}

func TestEffectWithoutAnyVariantDoesNotPanic(t *testing.T) {
	var effect Effect

	assert.Equal(t, int64(0), effect.GetCampaignId())
	assert.Equal(t, "", effect.GetRuleName())
	assert.False(t, effect.HasConditionIndex())
	_, ok := effect.GetTriggeredByCouponOk()
	assert.False(t, ok)
}

func TestEffectOptionalSharedFieldAccessors(t *testing.T) {
	effects := readEffects(t)

	assert.True(t, effects[0].HasConditionIndex())
	conditionIndex, ok := effects[0].GetConditionIndexOk()
	require.True(t, ok)
	assert.Equal(t, int64(786), *conditionIndex)

	assert.False(t, effects[1].HasConditionIndex())
	assert.False(t, effects[1].HasTriggeredByCoupon())
}

func TestEffectAsEffectHelpersFillTheSharedFields(t *testing.T) {
	effects := append(readEffects(t), readEffectsFrom(t, otherTypesStateJSON)...)

	helpers := []Effect{
		EffectSetDiscountAsEffect(effects[0].EffectSetDiscount),
		EffectRejectCouponAsEffect(effects[1].EffectRejectCoupon),
		EffectCustomEffectAsEffect(effects[2].EffectCustomEffect),
		EffectRollbackCouponAsEffect(effects[3].EffectRollbackCoupon),
	}
	for i, effect := range helpers {
		assert.Equal(t, effects[i].GetCampaignId(), effect.GetCampaignId())
		assert.Equal(t, effects[i].GetRuleName(), effect.GetRuleName())
		assert.Equal(t, effects[i].GetEffectType(), effect.GetEffectType())
	}
}

func TestEffectSharedFieldsAreReadableFromAnIncompleteVariant(t *testing.T) {
	// Built in code, most required fields are still missing: reading must not panic
	partial := &EffectRejectCoupon{}
	partial.CampaignId = 9
	partial.RuleName = "partial"

	effect := Effect{EffectRejectCoupon: partial}

	assert.Equal(t, int64(9), effect.GetCampaignId())
	assert.Equal(t, "partial", effect.GetRuleName())
	assert.Equal(t, int64(0), effect.GetRulesetId())
}

func TestEffectStillMarshalsToTheWireFormat(t *testing.T) {
	var state struct {
		Effects []map[string]interface{} `json:"effects"`
	}
	require.NoError(t, json.Unmarshal([]byte(stateJSON), &state))

	for i, effect := range readEffects(t) {
		data, err := json.Marshal(effect)
		require.NoError(t, err)

		var actual map[string]interface{}
		require.NoError(t, json.Unmarshal(data, &actual))

		expectedKeys := make([]string, 0)
		for key := range state.Effects[i] {
			expectedKeys = append(expectedKeys, key)
		}
		actualKeys := make([]string, 0)
		for key := range actual {
			actualKeys = append(actualKeys, key)
		}
		assert.ElementsMatch(t, expectedKeys, actualKeys)
		assert.Equal(t, state.Effects[i]["campaignId"], actual["campaignId"])
	}
}

// An effect type this SDK does not know yet (a newer API) is not an error in Go: the upstream
// generator template ignores it, no variant is set. The shared fields stay readable.
func TestEffectUnknownEffectTypeIsNotAnErrorAndKeepsTheSharedFields(t *testing.T) {
	var effect Effect
	err := json.Unmarshal([]byte(`{"campaignId": 1, "rulesetId": 2, "ruleIndex": 0, "ruleName": "future", "effectType": "doesNotExist", "props": {}}`), &effect)

	require.NoError(t, err)
	assert.Nil(t, effect.EffectSetDiscount)
	assert.Nil(t, effect.EffectRejectCoupon)
	assert.Equal(t, int64(1), effect.GetCampaignId())
	assert.Equal(t, "future", effect.GetRuleName())
}

func TestEffectSharedFieldsFollowChangesMadeAfterParsing(t *testing.T) {
	effects := readEffects(t)

	effects[0].EffectSetDiscount.CampaignId = 5
	effects[0].EffectSetDiscount.RuleName = "Renamed"

	assert.Equal(t, int64(5), effects[0].GetCampaignId())
	assert.Equal(t, "Renamed", effects[0].GetRuleName())
}

func TestEveryEffectTypeExposesTheSharedFields(t *testing.T) {
	// One instance of every typed effect the wrapper can hold, found through the wrapper itself
	effectType := reflect.TypeOf(Effect{})
	checked := 0
	for i := 0; i < effectType.NumField(); i++ {
		field := effectType.Field(i)
		if field.Anonymous || field.Type.Kind() != reflect.Ptr {
			continue
		}
		variant := reflect.New(field.Type.Elem())
		variant.Elem().FieldByName("CampaignId").SetInt(31)
		variant.Elem().FieldByName("RuleName").SetString("rule of " + field.Name)

		var effect Effect
		reflect.ValueOf(&effect).Elem().Field(i).Set(variant)

		assert.Equal(t, int64(31), effect.GetCampaignId(), field.Name)
		assert.Equal(t, "rule of "+field.Name, effect.GetRuleName(), field.Name)
		checked++
	}
	assert.Greater(t, checked, 0)
}
