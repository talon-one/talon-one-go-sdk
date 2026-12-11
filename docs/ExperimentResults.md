# ExperimentResults

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Variants** | [**[]ExperimentVariantResult**](ExperimentVariantResult.md) |  | 
**Confidence** | [**ExperimentVariantResultConfidence**](ExperimentVariantResultConfidence.md) | **Deprecated.** Use the &#x60;confidence&#x60; property of each &#x60;ExperimentVariantResult&#x60; instead. Still returned for backwards compatibility, but only contains the confidence of the variant with &#x60;order: 1&#x60; relative to the baseline variant (&#x60;order: 0&#x60;). Confidence for any other variants is not included. | 

## Methods

### NewExperimentResults

`func NewExperimentResults(variants []ExperimentVariantResult, confidence ExperimentVariantResultConfidence, ) *ExperimentResults`

NewExperimentResults instantiates a new ExperimentResults object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewExperimentResultsWithDefaults

`func NewExperimentResultsWithDefaults() *ExperimentResults`

NewExperimentResultsWithDefaults instantiates a new ExperimentResults object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetVariants

`func (o *ExperimentResults) GetVariants() []ExperimentVariantResult`

GetVariants returns the Variants field if non-nil, zero value otherwise.

### GetVariantsOk

`func (o *ExperimentResults) GetVariantsOk() (*[]ExperimentVariantResult, bool)`

GetVariantsOk returns a tuple with the Variants field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVariants

`func (o *ExperimentResults) SetVariants(v []ExperimentVariantResult)`

SetVariants sets Variants field to given value.


### GetConfidence

`func (o *ExperimentResults) GetConfidence() ExperimentVariantResultConfidence`

GetConfidence returns the Confidence field if non-nil, zero value otherwise.

### GetConfidenceOk

`func (o *ExperimentResults) GetConfidenceOk() (*ExperimentVariantResultConfidence, bool)`

GetConfidenceOk returns a tuple with the Confidence field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetConfidence

`func (o *ExperimentResults) SetConfidence(v ExperimentVariantResultConfidence)`

SetConfidence sets Confidence field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


