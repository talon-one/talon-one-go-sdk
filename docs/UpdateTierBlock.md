# UpdateTierBlock

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | Pointer to **string** | Unique identifier for this block. | [optional] [readonly] 
**Type** | **string** | Identifies the block variant and determines which additional properties are present in it. | 
**Tags** | Pointer to **[]string** | Semantic labels attached to this block. | [optional] [readonly] 
**Operator** | **string** | The action to perform. | 
**Program** | Pointer to [**UpdateTierBlock1Program**](UpdateTierBlock1Program.md) |  | [optional] 
**Subledger** | **string** | The name of the subledger to update the tier in, if subledgers are enabled for the loyalty program. Can be empty if this block boosts the tier in the loyalty program&#39;s main ledger instead of a subledger. | 
**Tier** | [**TierBlockReference**](TierBlockReference.md) | The tier to update. | 
**Reason** | **string** | The reason for the tier update.  | 
**ExpiryDate** | **interface{}** | Expiration date of the loyalty tier boost. | 

## Methods

### NewUpdateTierBlock

`func NewUpdateTierBlock(type_ string, operator string, subledger string, tier TierBlockReference, reason string, expiryDate interface{}, ) *UpdateTierBlock`

NewUpdateTierBlock instantiates a new UpdateTierBlock object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewUpdateTierBlockWithDefaults

`func NewUpdateTierBlockWithDefaults() *UpdateTierBlock`

NewUpdateTierBlockWithDefaults instantiates a new UpdateTierBlock object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *UpdateTierBlock) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *UpdateTierBlock) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *UpdateTierBlock) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *UpdateTierBlock) HasId() bool`

HasId returns a boolean if a field has been set.

### GetType

`func (o *UpdateTierBlock) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *UpdateTierBlock) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *UpdateTierBlock) SetType(v string)`

SetType sets Type field to given value.


### GetTags

`func (o *UpdateTierBlock) GetTags() []string`

GetTags returns the Tags field if non-nil, zero value otherwise.

### GetTagsOk

`func (o *UpdateTierBlock) GetTagsOk() (*[]string, bool)`

GetTagsOk returns a tuple with the Tags field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTags

`func (o *UpdateTierBlock) SetTags(v []string)`

SetTags sets Tags field to given value.

### HasTags

`func (o *UpdateTierBlock) HasTags() bool`

HasTags returns a boolean if a field has been set.

### GetOperator

`func (o *UpdateTierBlock) GetOperator() string`

GetOperator returns the Operator field if non-nil, zero value otherwise.

### GetOperatorOk

`func (o *UpdateTierBlock) GetOperatorOk() (*string, bool)`

GetOperatorOk returns a tuple with the Operator field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOperator

`func (o *UpdateTierBlock) SetOperator(v string)`

SetOperator sets Operator field to given value.


### GetProgram

`func (o *UpdateTierBlock) GetProgram() UpdateTierBlock1Program`

GetProgram returns the Program field if non-nil, zero value otherwise.

### GetProgramOk

`func (o *UpdateTierBlock) GetProgramOk() (*UpdateTierBlock1Program, bool)`

GetProgramOk returns a tuple with the Program field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProgram

`func (o *UpdateTierBlock) SetProgram(v UpdateTierBlock1Program)`

SetProgram sets Program field to given value.

### HasProgram

`func (o *UpdateTierBlock) HasProgram() bool`

HasProgram returns a boolean if a field has been set.

### GetSubledger

`func (o *UpdateTierBlock) GetSubledger() string`

GetSubledger returns the Subledger field if non-nil, zero value otherwise.

### GetSubledgerOk

`func (o *UpdateTierBlock) GetSubledgerOk() (*string, bool)`

GetSubledgerOk returns a tuple with the Subledger field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSubledger

`func (o *UpdateTierBlock) SetSubledger(v string)`

SetSubledger sets Subledger field to given value.


### GetTier

`func (o *UpdateTierBlock) GetTier() TierBlockReference`

GetTier returns the Tier field if non-nil, zero value otherwise.

### GetTierOk

`func (o *UpdateTierBlock) GetTierOk() (*TierBlockReference, bool)`

GetTierOk returns a tuple with the Tier field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTier

`func (o *UpdateTierBlock) SetTier(v TierBlockReference)`

SetTier sets Tier field to given value.


### GetReason

`func (o *UpdateTierBlock) GetReason() string`

GetReason returns the Reason field if non-nil, zero value otherwise.

### GetReasonOk

`func (o *UpdateTierBlock) GetReasonOk() (*string, bool)`

GetReasonOk returns a tuple with the Reason field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReason

`func (o *UpdateTierBlock) SetReason(v string)`

SetReason sets Reason field to given value.


### GetExpiryDate

`func (o *UpdateTierBlock) GetExpiryDate() interface{}`

GetExpiryDate returns the ExpiryDate field if non-nil, zero value otherwise.

### GetExpiryDateOk

`func (o *UpdateTierBlock) GetExpiryDateOk() (*interface{}, bool)`

GetExpiryDateOk returns a tuple with the ExpiryDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExpiryDate

`func (o *UpdateTierBlock) SetExpiryDate(v interface{})`

SetExpiryDate sets ExpiryDate field to given value.


### SetExpiryDateNil

`func (o *UpdateTierBlock) SetExpiryDateNil(b bool)`

 SetExpiryDateNil sets the value for ExpiryDate to be an explicit nil

### UnsetExpiryDate
`func (o *UpdateTierBlock) UnsetExpiryDate()`

UnsetExpiryDate ensures that no value is present for ExpiryDate, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


