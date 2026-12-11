# ExperimentConfidenceTimelineDataPoint

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Date** | **time.Time** | The date-time this data point represents. | 
**Confidence** | [**ExperimentVariantResultConfidence**](ExperimentVariantResultConfidence.md) | **Deprecated.** Use &#x60;variantConfidences&#x60; instead. Still returned for backwards compatibility, but only covers the baseline variant and the first test variant. Confidence for any other variants is not included. | 
**VariantConfidences** | Pointer to [**[]ExperimentVariantConfidence**](ExperimentVariantConfidence.md) | Per-variant confidence relative to the baseline variant (&#x60;order: 0&#x60;), with one entry per test variant. Empty until there is sufficient data for all test variants. | [optional] 

## Methods

### NewExperimentConfidenceTimelineDataPoint

`func NewExperimentConfidenceTimelineDataPoint(date time.Time, confidence ExperimentVariantResultConfidence, ) *ExperimentConfidenceTimelineDataPoint`

NewExperimentConfidenceTimelineDataPoint instantiates a new ExperimentConfidenceTimelineDataPoint object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewExperimentConfidenceTimelineDataPointWithDefaults

`func NewExperimentConfidenceTimelineDataPointWithDefaults() *ExperimentConfidenceTimelineDataPoint`

NewExperimentConfidenceTimelineDataPointWithDefaults instantiates a new ExperimentConfidenceTimelineDataPoint object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDate

`func (o *ExperimentConfidenceTimelineDataPoint) GetDate() time.Time`

GetDate returns the Date field if non-nil, zero value otherwise.

### GetDateOk

`func (o *ExperimentConfidenceTimelineDataPoint) GetDateOk() (*time.Time, bool)`

GetDateOk returns a tuple with the Date field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDate

`func (o *ExperimentConfidenceTimelineDataPoint) SetDate(v time.Time)`

SetDate sets Date field to given value.


### GetConfidence

`func (o *ExperimentConfidenceTimelineDataPoint) GetConfidence() ExperimentVariantResultConfidence`

GetConfidence returns the Confidence field if non-nil, zero value otherwise.

### GetConfidenceOk

`func (o *ExperimentConfidenceTimelineDataPoint) GetConfidenceOk() (*ExperimentVariantResultConfidence, bool)`

GetConfidenceOk returns a tuple with the Confidence field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetConfidence

`func (o *ExperimentConfidenceTimelineDataPoint) SetConfidence(v ExperimentVariantResultConfidence)`

SetConfidence sets Confidence field to given value.


### GetVariantConfidences

`func (o *ExperimentConfidenceTimelineDataPoint) GetVariantConfidences() []ExperimentVariantConfidence`

GetVariantConfidences returns the VariantConfidences field if non-nil, zero value otherwise.

### GetVariantConfidencesOk

`func (o *ExperimentConfidenceTimelineDataPoint) GetVariantConfidencesOk() (*[]ExperimentVariantConfidence, bool)`

GetVariantConfidencesOk returns a tuple with the VariantConfidences field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVariantConfidences

`func (o *ExperimentConfidenceTimelineDataPoint) SetVariantConfidences(v []ExperimentVariantConfidence)`

SetVariantConfidences sets VariantConfidences field to given value.

### HasVariantConfidences

`func (o *ExperimentConfidenceTimelineDataPoint) HasVariantConfidences() bool`

HasVariantConfidences returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


