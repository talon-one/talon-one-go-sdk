# WithinCheckAttributeBlock1Start

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Time** | **interface{}** | The time to compare. | 
**Components** | **[]string** | The parts of &#x60;time&#x60; to compare: &#x60;year&#x60;, &#x60;month&#x60;, &#x60;day&#x60;, &#x60;hour&#x60; or &#x60;minute&#x60;. &#x60;equals&#x60; and &#x60;not(equals)&#x60; also accept &#x60;second&#x60; unless &#x60;timezoneInsensitive&#x60; is &#x60;true&#x60;. A day-of-week &#x60;attribute&#x60; uses &#x60;dayOfWeek&#x60;. | 

## Methods

### NewWithinCheckAttributeBlock1Start

`func NewWithinCheckAttributeBlock1Start(time interface{}, components []string, ) *WithinCheckAttributeBlock1Start`

NewWithinCheckAttributeBlock1Start instantiates a new WithinCheckAttributeBlock1Start object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewWithinCheckAttributeBlock1StartWithDefaults

`func NewWithinCheckAttributeBlock1StartWithDefaults() *WithinCheckAttributeBlock1Start`

NewWithinCheckAttributeBlock1StartWithDefaults instantiates a new WithinCheckAttributeBlock1Start object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetTime

`func (o *WithinCheckAttributeBlock1Start) GetTime() interface{}`

GetTime returns the Time field if non-nil, zero value otherwise.

### GetTimeOk

`func (o *WithinCheckAttributeBlock1Start) GetTimeOk() (*interface{}, bool)`

GetTimeOk returns a tuple with the Time field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTime

`func (o *WithinCheckAttributeBlock1Start) SetTime(v interface{})`

SetTime sets Time field to given value.


### SetTimeNil

`func (o *WithinCheckAttributeBlock1Start) SetTimeNil(b bool)`

 SetTimeNil sets the value for Time to be an explicit nil

### UnsetTime
`func (o *WithinCheckAttributeBlock1Start) UnsetTime()`

UnsetTime ensures that no value is present for Time, not even an explicit nil
### GetComponents

`func (o *WithinCheckAttributeBlock1Start) GetComponents() []string`

GetComponents returns the Components field if non-nil, zero value otherwise.

### GetComponentsOk

`func (o *WithinCheckAttributeBlock1Start) GetComponentsOk() (*[]string, bool)`

GetComponentsOk returns a tuple with the Components field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetComponents

`func (o *WithinCheckAttributeBlock1Start) SetComponents(v []string)`

SetComponents sets Components field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


