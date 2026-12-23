# IntegrationHubJobStatus

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Status** | **string** | The status of the job. | 
**EventCount** | Pointer to **int64** | The number of events the job emitted. Only set when &#x60;status&#x60; is &#x60;done&#x60;, and &#x60;0&#x60; when the job found no events.  | [optional] 

## Methods

### NewIntegrationHubJobStatus

`func NewIntegrationHubJobStatus(status string, ) *IntegrationHubJobStatus`

NewIntegrationHubJobStatus instantiates a new IntegrationHubJobStatus object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewIntegrationHubJobStatusWithDefaults

`func NewIntegrationHubJobStatusWithDefaults() *IntegrationHubJobStatus`

NewIntegrationHubJobStatusWithDefaults instantiates a new IntegrationHubJobStatus object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetStatus

`func (o *IntegrationHubJobStatus) GetStatus() string`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *IntegrationHubJobStatus) GetStatusOk() (*string, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *IntegrationHubJobStatus) SetStatus(v string)`

SetStatus sets Status field to given value.


### GetEventCount

`func (o *IntegrationHubJobStatus) GetEventCount() int64`

GetEventCount returns the EventCount field if non-nil, zero value otherwise.

### GetEventCountOk

`func (o *IntegrationHubJobStatus) GetEventCountOk() (*int64, bool)`

GetEventCountOk returns a tuple with the EventCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEventCount

`func (o *IntegrationHubJobStatus) SetEventCount(v int64)`

SetEventCount sets EventCount field to given value.

### HasEventCount

`func (o *IntegrationHubJobStatus) HasEventCount() bool`

HasEventCount returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


