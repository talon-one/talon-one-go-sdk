# ScalarCheckAttributeBlock

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | Pointer to **string** | Unique identifier for this block. | [optional] [readonly] 
**Type** | **string** | A block discriminator of type &#x60;checkAttribute&#x60;. | 
**Tags** | Pointer to **[]string** | Semantic labels attached to this block. | [optional] [readonly] 
**Operator** | **string** | The comparison operator applied to the attribute. | 
**Attribute** | **interface{}** | The attribute path identifier (e.g. \&quot;$Session.Total\&quot;), or a &#x60;MaskedTime&#x60; object for a day-of-week check. | 
**Value** | **interface{}** | The comparison value for this operator. To compare only some parts of a time, use a &#x60;MaskedTime&#x60; object with &#x60;equals&#x60; or &#x60;not(equals)&#x60;, or a list of them with &#x60;oneOf&#x60; or &#x60;not(oneOf)&#x60;. With &#x60;equals&#x60; or &#x60;not(equals)&#x60;, an RFC3339 timestamp matches on the date only. | 
**Min** | Pointer to **interface{}** | The minimum value allowed for the &#x60;between&#x60; operator. | [optional] 
**Max** | Pointer to **interface{}** | The maximum value allowed for the &#x60;between&#x60; operator. | [optional] 
**Start** | Pointer to [**CheckAttributeBlockBase1Start**](CheckAttributeBlockBase1Start.md) |  | [optional] 
**End** | Pointer to [**CheckAttributeBlockBase1End**](CheckAttributeBlockBase1End.md) |  | [optional] 
**StartInclusive** | Pointer to **bool** | Whether the range for &#x60;within&#x60; and &#x60;not(within)&#x60; includes &#x60;start&#x60;. Must be &#x60;true&#x60; for &#x60;MaskedTime&#x60; bounds and &#x60;false&#x60; otherwise. Defaults to the required value. | [optional] 
**EndInclusive** | Pointer to **bool** | Whether the range for &#x60;within&#x60; and &#x60;not(within)&#x60; includes &#x60;end&#x60;. Must be &#x60;true&#x60; for &#x60;MaskedTime&#x60; bounds and &#x60;false&#x60; otherwise. Defaults to the required value. | [optional] 
**TimezoneInsensitive** | Pointer to **bool** | Whether to compare times without converting them to the time zone of the Application. Applies to &#x60;equals&#x60; and &#x60;not(equals)&#x60; with a &#x60;MaskedTime&#x60; object (default &#x60;false&#x60;) or an RFC3339 timestamp (default &#x60;true&#x60;). &#x60;oneOf&#x60; and &#x60;not(oneOf)&#x60; with a list of &#x60;MaskedTime&#x60; objects ignore this property and do not convert time zones. Must be &#x60;false&#x60; or omitted for &#x60;within&#x60; and &#x60;not(within)&#x60;. | [optional] 
**Values** | Pointer to **interface{}** | The set of values to match against for list operators. For location operators (&#x60;in&#x60;, &#x60;not(in)&#x60;), an array of objects with a &#x60;geometry&#x60; (see &#x60;GeoJSONGeometry&#x60;) and an optional &#x60;name&#x60;, or a string reference to a list attribute. For &#x60;oneOf&#x60; and &#x60;not(oneOf)&#x60;, a list of &#x60;MaskedTime&#x60; objects with the same components. | [optional] 
**Count** | Pointer to **interface{}** | The count threshold for &#x60;containsAtLeast&#x60; and &#x60;containsExactly&#x60; operators. | [optional] 
**OnFailure** | Pointer to [**[]Block**](Block.md) | Promotion blocks evaluated when this block fails or returns false. | [optional] 

## Methods

### NewScalarCheckAttributeBlock

`func NewScalarCheckAttributeBlock(type_ string, operator string, attribute interface{}, value interface{}, ) *ScalarCheckAttributeBlock`

NewScalarCheckAttributeBlock instantiates a new ScalarCheckAttributeBlock object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewScalarCheckAttributeBlockWithDefaults

`func NewScalarCheckAttributeBlockWithDefaults() *ScalarCheckAttributeBlock`

NewScalarCheckAttributeBlockWithDefaults instantiates a new ScalarCheckAttributeBlock object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *ScalarCheckAttributeBlock) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *ScalarCheckAttributeBlock) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *ScalarCheckAttributeBlock) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *ScalarCheckAttributeBlock) HasId() bool`

HasId returns a boolean if a field has been set.

### GetType

`func (o *ScalarCheckAttributeBlock) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *ScalarCheckAttributeBlock) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *ScalarCheckAttributeBlock) SetType(v string)`

SetType sets Type field to given value.


### GetTags

`func (o *ScalarCheckAttributeBlock) GetTags() []string`

GetTags returns the Tags field if non-nil, zero value otherwise.

### GetTagsOk

`func (o *ScalarCheckAttributeBlock) GetTagsOk() (*[]string, bool)`

GetTagsOk returns a tuple with the Tags field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTags

`func (o *ScalarCheckAttributeBlock) SetTags(v []string)`

SetTags sets Tags field to given value.

### HasTags

`func (o *ScalarCheckAttributeBlock) HasTags() bool`

HasTags returns a boolean if a field has been set.

### GetOperator

`func (o *ScalarCheckAttributeBlock) GetOperator() string`

GetOperator returns the Operator field if non-nil, zero value otherwise.

### GetOperatorOk

`func (o *ScalarCheckAttributeBlock) GetOperatorOk() (*string, bool)`

GetOperatorOk returns a tuple with the Operator field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOperator

`func (o *ScalarCheckAttributeBlock) SetOperator(v string)`

SetOperator sets Operator field to given value.


### GetAttribute

`func (o *ScalarCheckAttributeBlock) GetAttribute() interface{}`

GetAttribute returns the Attribute field if non-nil, zero value otherwise.

### GetAttributeOk

`func (o *ScalarCheckAttributeBlock) GetAttributeOk() (*interface{}, bool)`

GetAttributeOk returns a tuple with the Attribute field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttribute

`func (o *ScalarCheckAttributeBlock) SetAttribute(v interface{})`

SetAttribute sets Attribute field to given value.


### SetAttributeNil

`func (o *ScalarCheckAttributeBlock) SetAttributeNil(b bool)`

 SetAttributeNil sets the value for Attribute to be an explicit nil

### UnsetAttribute
`func (o *ScalarCheckAttributeBlock) UnsetAttribute()`

UnsetAttribute ensures that no value is present for Attribute, not even an explicit nil
### GetValue

`func (o *ScalarCheckAttributeBlock) GetValue() interface{}`

GetValue returns the Value field if non-nil, zero value otherwise.

### GetValueOk

`func (o *ScalarCheckAttributeBlock) GetValueOk() (*interface{}, bool)`

GetValueOk returns a tuple with the Value field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetValue

`func (o *ScalarCheckAttributeBlock) SetValue(v interface{})`

SetValue sets Value field to given value.


### SetValueNil

`func (o *ScalarCheckAttributeBlock) SetValueNil(b bool)`

 SetValueNil sets the value for Value to be an explicit nil

### UnsetValue
`func (o *ScalarCheckAttributeBlock) UnsetValue()`

UnsetValue ensures that no value is present for Value, not even an explicit nil
### GetMin

`func (o *ScalarCheckAttributeBlock) GetMin() interface{}`

GetMin returns the Min field if non-nil, zero value otherwise.

### GetMinOk

`func (o *ScalarCheckAttributeBlock) GetMinOk() (*interface{}, bool)`

GetMinOk returns a tuple with the Min field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMin

`func (o *ScalarCheckAttributeBlock) SetMin(v interface{})`

SetMin sets Min field to given value.

### HasMin

`func (o *ScalarCheckAttributeBlock) HasMin() bool`

HasMin returns a boolean if a field has been set.

### SetMinNil

`func (o *ScalarCheckAttributeBlock) SetMinNil(b bool)`

 SetMinNil sets the value for Min to be an explicit nil

### UnsetMin
`func (o *ScalarCheckAttributeBlock) UnsetMin()`

UnsetMin ensures that no value is present for Min, not even an explicit nil
### GetMax

`func (o *ScalarCheckAttributeBlock) GetMax() interface{}`

GetMax returns the Max field if non-nil, zero value otherwise.

### GetMaxOk

`func (o *ScalarCheckAttributeBlock) GetMaxOk() (*interface{}, bool)`

GetMaxOk returns a tuple with the Max field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMax

`func (o *ScalarCheckAttributeBlock) SetMax(v interface{})`

SetMax sets Max field to given value.

### HasMax

`func (o *ScalarCheckAttributeBlock) HasMax() bool`

HasMax returns a boolean if a field has been set.

### SetMaxNil

`func (o *ScalarCheckAttributeBlock) SetMaxNil(b bool)`

 SetMaxNil sets the value for Max to be an explicit nil

### UnsetMax
`func (o *ScalarCheckAttributeBlock) UnsetMax()`

UnsetMax ensures that no value is present for Max, not even an explicit nil
### GetStart

`func (o *ScalarCheckAttributeBlock) GetStart() CheckAttributeBlockBase1Start`

GetStart returns the Start field if non-nil, zero value otherwise.

### GetStartOk

`func (o *ScalarCheckAttributeBlock) GetStartOk() (*CheckAttributeBlockBase1Start, bool)`

GetStartOk returns a tuple with the Start field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStart

`func (o *ScalarCheckAttributeBlock) SetStart(v CheckAttributeBlockBase1Start)`

SetStart sets Start field to given value.

### HasStart

`func (o *ScalarCheckAttributeBlock) HasStart() bool`

HasStart returns a boolean if a field has been set.

### GetEnd

`func (o *ScalarCheckAttributeBlock) GetEnd() CheckAttributeBlockBase1End`

GetEnd returns the End field if non-nil, zero value otherwise.

### GetEndOk

`func (o *ScalarCheckAttributeBlock) GetEndOk() (*CheckAttributeBlockBase1End, bool)`

GetEndOk returns a tuple with the End field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnd

`func (o *ScalarCheckAttributeBlock) SetEnd(v CheckAttributeBlockBase1End)`

SetEnd sets End field to given value.

### HasEnd

`func (o *ScalarCheckAttributeBlock) HasEnd() bool`

HasEnd returns a boolean if a field has been set.

### GetStartInclusive

`func (o *ScalarCheckAttributeBlock) GetStartInclusive() bool`

GetStartInclusive returns the StartInclusive field if non-nil, zero value otherwise.

### GetStartInclusiveOk

`func (o *ScalarCheckAttributeBlock) GetStartInclusiveOk() (*bool, bool)`

GetStartInclusiveOk returns a tuple with the StartInclusive field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStartInclusive

`func (o *ScalarCheckAttributeBlock) SetStartInclusive(v bool)`

SetStartInclusive sets StartInclusive field to given value.

### HasStartInclusive

`func (o *ScalarCheckAttributeBlock) HasStartInclusive() bool`

HasStartInclusive returns a boolean if a field has been set.

### GetEndInclusive

`func (o *ScalarCheckAttributeBlock) GetEndInclusive() bool`

GetEndInclusive returns the EndInclusive field if non-nil, zero value otherwise.

### GetEndInclusiveOk

`func (o *ScalarCheckAttributeBlock) GetEndInclusiveOk() (*bool, bool)`

GetEndInclusiveOk returns a tuple with the EndInclusive field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEndInclusive

`func (o *ScalarCheckAttributeBlock) SetEndInclusive(v bool)`

SetEndInclusive sets EndInclusive field to given value.

### HasEndInclusive

`func (o *ScalarCheckAttributeBlock) HasEndInclusive() bool`

HasEndInclusive returns a boolean if a field has been set.

### GetTimezoneInsensitive

`func (o *ScalarCheckAttributeBlock) GetTimezoneInsensitive() bool`

GetTimezoneInsensitive returns the TimezoneInsensitive field if non-nil, zero value otherwise.

### GetTimezoneInsensitiveOk

`func (o *ScalarCheckAttributeBlock) GetTimezoneInsensitiveOk() (*bool, bool)`

GetTimezoneInsensitiveOk returns a tuple with the TimezoneInsensitive field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTimezoneInsensitive

`func (o *ScalarCheckAttributeBlock) SetTimezoneInsensitive(v bool)`

SetTimezoneInsensitive sets TimezoneInsensitive field to given value.

### HasTimezoneInsensitive

`func (o *ScalarCheckAttributeBlock) HasTimezoneInsensitive() bool`

HasTimezoneInsensitive returns a boolean if a field has been set.

### GetValues

`func (o *ScalarCheckAttributeBlock) GetValues() interface{}`

GetValues returns the Values field if non-nil, zero value otherwise.

### GetValuesOk

`func (o *ScalarCheckAttributeBlock) GetValuesOk() (*interface{}, bool)`

GetValuesOk returns a tuple with the Values field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetValues

`func (o *ScalarCheckAttributeBlock) SetValues(v interface{})`

SetValues sets Values field to given value.

### HasValues

`func (o *ScalarCheckAttributeBlock) HasValues() bool`

HasValues returns a boolean if a field has been set.

### SetValuesNil

`func (o *ScalarCheckAttributeBlock) SetValuesNil(b bool)`

 SetValuesNil sets the value for Values to be an explicit nil

### UnsetValues
`func (o *ScalarCheckAttributeBlock) UnsetValues()`

UnsetValues ensures that no value is present for Values, not even an explicit nil
### GetCount

`func (o *ScalarCheckAttributeBlock) GetCount() interface{}`

GetCount returns the Count field if non-nil, zero value otherwise.

### GetCountOk

`func (o *ScalarCheckAttributeBlock) GetCountOk() (*interface{}, bool)`

GetCountOk returns a tuple with the Count field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCount

`func (o *ScalarCheckAttributeBlock) SetCount(v interface{})`

SetCount sets Count field to given value.

### HasCount

`func (o *ScalarCheckAttributeBlock) HasCount() bool`

HasCount returns a boolean if a field has been set.

### SetCountNil

`func (o *ScalarCheckAttributeBlock) SetCountNil(b bool)`

 SetCountNil sets the value for Count to be an explicit nil

### UnsetCount
`func (o *ScalarCheckAttributeBlock) UnsetCount()`

UnsetCount ensures that no value is present for Count, not even an explicit nil
### GetOnFailure

`func (o *ScalarCheckAttributeBlock) GetOnFailure() []Block`

GetOnFailure returns the OnFailure field if non-nil, zero value otherwise.

### GetOnFailureOk

`func (o *ScalarCheckAttributeBlock) GetOnFailureOk() (*[]Block, bool)`

GetOnFailureOk returns a tuple with the OnFailure field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOnFailure

`func (o *ScalarCheckAttributeBlock) SetOnFailure(v []Block)`

SetOnFailure sets OnFailure field to given value.

### HasOnFailure

`func (o *ScalarCheckAttributeBlock) HasOnFailure() bool`

HasOnFailure returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


