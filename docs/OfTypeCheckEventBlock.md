# OfTypeCheckEventBlock

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | Pointer to **string** | Unique identifier for this block. | [optional] [readonly] 
**Type** | **string** | A block discriminator of type &#x60;checkEvent&#x60;. | 
**Tags** | Pointer to **[]string** | Semantic labels attached to this block. | [optional] [readonly] 
**Operator** | **string** | The operator applied to the event. Must be &#x60;ofType&#x60;. | 
**EventType** | **string** | The event type to check against. | 
**Matchers** | Pointer to [**[]Block**](Block.md) | Conditions on the event&#39;s attributes. All must pass. A bare &#x60;attribute&#x60; name refers to an event attribute. In requests, each must be a &#x60;checkAttribute&#x60; block without &#x60;onFailure&#x60;. | [optional] 
**OnFailure** | Pointer to [**[]Block**](Block.md) | Promotion blocks evaluated when this block fails or returns false. | [optional] 

## Methods

### NewOfTypeCheckEventBlock

`func NewOfTypeCheckEventBlock(type_ string, operator string, eventType string, ) *OfTypeCheckEventBlock`

NewOfTypeCheckEventBlock instantiates a new OfTypeCheckEventBlock object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOfTypeCheckEventBlockWithDefaults

`func NewOfTypeCheckEventBlockWithDefaults() *OfTypeCheckEventBlock`

NewOfTypeCheckEventBlockWithDefaults instantiates a new OfTypeCheckEventBlock object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *OfTypeCheckEventBlock) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *OfTypeCheckEventBlock) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *OfTypeCheckEventBlock) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *OfTypeCheckEventBlock) HasId() bool`

HasId returns a boolean if a field has been set.

### GetType

`func (o *OfTypeCheckEventBlock) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *OfTypeCheckEventBlock) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *OfTypeCheckEventBlock) SetType(v string)`

SetType sets Type field to given value.


### GetTags

`func (o *OfTypeCheckEventBlock) GetTags() []string`

GetTags returns the Tags field if non-nil, zero value otherwise.

### GetTagsOk

`func (o *OfTypeCheckEventBlock) GetTagsOk() (*[]string, bool)`

GetTagsOk returns a tuple with the Tags field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTags

`func (o *OfTypeCheckEventBlock) SetTags(v []string)`

SetTags sets Tags field to given value.

### HasTags

`func (o *OfTypeCheckEventBlock) HasTags() bool`

HasTags returns a boolean if a field has been set.

### GetOperator

`func (o *OfTypeCheckEventBlock) GetOperator() string`

GetOperator returns the Operator field if non-nil, zero value otherwise.

### GetOperatorOk

`func (o *OfTypeCheckEventBlock) GetOperatorOk() (*string, bool)`

GetOperatorOk returns a tuple with the Operator field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOperator

`func (o *OfTypeCheckEventBlock) SetOperator(v string)`

SetOperator sets Operator field to given value.


### GetEventType

`func (o *OfTypeCheckEventBlock) GetEventType() string`

GetEventType returns the EventType field if non-nil, zero value otherwise.

### GetEventTypeOk

`func (o *OfTypeCheckEventBlock) GetEventTypeOk() (*string, bool)`

GetEventTypeOk returns a tuple with the EventType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEventType

`func (o *OfTypeCheckEventBlock) SetEventType(v string)`

SetEventType sets EventType field to given value.


### GetMatchers

`func (o *OfTypeCheckEventBlock) GetMatchers() []Block`

GetMatchers returns the Matchers field if non-nil, zero value otherwise.

### GetMatchersOk

`func (o *OfTypeCheckEventBlock) GetMatchersOk() (*[]Block, bool)`

GetMatchersOk returns a tuple with the Matchers field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMatchers

`func (o *OfTypeCheckEventBlock) SetMatchers(v []Block)`

SetMatchers sets Matchers field to given value.

### HasMatchers

`func (o *OfTypeCheckEventBlock) HasMatchers() bool`

HasMatchers returns a boolean if a field has been set.

### GetOnFailure

`func (o *OfTypeCheckEventBlock) GetOnFailure() []Block`

GetOnFailure returns the OnFailure field if non-nil, zero value otherwise.

### GetOnFailureOk

`func (o *OfTypeCheckEventBlock) GetOnFailureOk() (*[]Block, bool)`

GetOnFailureOk returns a tuple with the OnFailure field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOnFailure

`func (o *OfTypeCheckEventBlock) SetOnFailure(v []Block)`

SetOnFailure sets OnFailure field to given value.

### HasOnFailure

`func (o *OfTypeCheckEventBlock) HasOnFailure() bool`

HasOnFailure returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


