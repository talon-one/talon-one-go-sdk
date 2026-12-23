# NewIntegrationHubJob

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Type** | **string** | The type of integration hub job. | 
**BatchSize** | Pointer to **int64** | The number of events processed per batch. | [optional] [default to 1000]
**Params** | [**IntegrationHubJobParams**](IntegrationHubJobParams.md) |  | 

## Methods

### NewNewIntegrationHubJob

`func NewNewIntegrationHubJob(type_ string, params IntegrationHubJobParams, ) *NewIntegrationHubJob`

NewNewIntegrationHubJob instantiates a new NewIntegrationHubJob object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewNewIntegrationHubJobWithDefaults

`func NewNewIntegrationHubJobWithDefaults() *NewIntegrationHubJob`

NewNewIntegrationHubJobWithDefaults instantiates a new NewIntegrationHubJob object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetType

`func (o *NewIntegrationHubJob) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *NewIntegrationHubJob) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *NewIntegrationHubJob) SetType(v string)`

SetType sets Type field to given value.


### GetBatchSize

`func (o *NewIntegrationHubJob) GetBatchSize() int64`

GetBatchSize returns the BatchSize field if non-nil, zero value otherwise.

### GetBatchSizeOk

`func (o *NewIntegrationHubJob) GetBatchSizeOk() (*int64, bool)`

GetBatchSizeOk returns a tuple with the BatchSize field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBatchSize

`func (o *NewIntegrationHubJob) SetBatchSize(v int64)`

SetBatchSize sets BatchSize field to given value.

### HasBatchSize

`func (o *NewIntegrationHubJob) HasBatchSize() bool`

HasBatchSize returns a boolean if a field has been set.

### GetParams

`func (o *NewIntegrationHubJob) GetParams() IntegrationHubJobParams`

GetParams returns the Params field if non-nil, zero value otherwise.

### GetParamsOk

`func (o *NewIntegrationHubJob) GetParamsOk() (*IntegrationHubJobParams, bool)`

GetParamsOk returns a tuple with the Params field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetParams

`func (o *NewIntegrationHubJob) SetParams(v IntegrationHubJobParams)`

SetParams sets Params field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


