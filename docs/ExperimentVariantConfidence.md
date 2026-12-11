# ExperimentVariantConfidence

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**VariantId** | **int64** | The ID of the variant. | 
**Order** | **int64** | The position of this variant in the experiment. Always ≥ 1 since the baseline variant (&#x60;order: 0&#x60;) is excluded from this array. | 
**Confidence** | [**ExperimentVariantResultConfidence**](ExperimentVariantResultConfidence.md) | The statistical confidence of this variant&#39;s performance relative to the baseline variant (&#x60;order: 0&#x60;). | 

## Methods

### NewExperimentVariantConfidence

`func NewExperimentVariantConfidence(variantId int64, order int64, confidence ExperimentVariantResultConfidence, ) *ExperimentVariantConfidence`

NewExperimentVariantConfidence instantiates a new ExperimentVariantConfidence object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewExperimentVariantConfidenceWithDefaults

`func NewExperimentVariantConfidenceWithDefaults() *ExperimentVariantConfidence`

NewExperimentVariantConfidenceWithDefaults instantiates a new ExperimentVariantConfidence object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetVariantId

`func (o *ExperimentVariantConfidence) GetVariantId() int64`

GetVariantId returns the VariantId field if non-nil, zero value otherwise.

### GetVariantIdOk

`func (o *ExperimentVariantConfidence) GetVariantIdOk() (*int64, bool)`

GetVariantIdOk returns a tuple with the VariantId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVariantId

`func (o *ExperimentVariantConfidence) SetVariantId(v int64)`

SetVariantId sets VariantId field to given value.


### GetOrder

`func (o *ExperimentVariantConfidence) GetOrder() int64`

GetOrder returns the Order field if non-nil, zero value otherwise.

### GetOrderOk

`func (o *ExperimentVariantConfidence) GetOrderOk() (*int64, bool)`

GetOrderOk returns a tuple with the Order field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOrder

`func (o *ExperimentVariantConfidence) SetOrder(v int64)`

SetOrder sets Order field to given value.


### GetConfidence

`func (o *ExperimentVariantConfidence) GetConfidence() ExperimentVariantResultConfidence`

GetConfidence returns the Confidence field if non-nil, zero value otherwise.

### GetConfidenceOk

`func (o *ExperimentVariantConfidence) GetConfidenceOk() (*ExperimentVariantResultConfidence, bool)`

GetConfidenceOk returns a tuple with the Confidence field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetConfidence

`func (o *ExperimentVariantConfidence) SetConfidence(v ExperimentVariantResultConfidence)`

SetConfidence sets Confidence field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


