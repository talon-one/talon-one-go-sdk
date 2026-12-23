# UpdateTierBlock1Program

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | **int64** | The ID of the loyalty program. | 
**Name** | Pointer to **string** | The internal name of the loyalty program. | [optional] [readonly] 
**Title** | Pointer to **string** | The display name of the loyalty program. | [optional] [readonly] 

## Methods

### NewUpdateTierBlock1Program

`func NewUpdateTierBlock1Program(id int64, ) *UpdateTierBlock1Program`

NewUpdateTierBlock1Program instantiates a new UpdateTierBlock1Program object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewUpdateTierBlock1ProgramWithDefaults

`func NewUpdateTierBlock1ProgramWithDefaults() *UpdateTierBlock1Program`

NewUpdateTierBlock1ProgramWithDefaults instantiates a new UpdateTierBlock1Program object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *UpdateTierBlock1Program) GetId() int64`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *UpdateTierBlock1Program) GetIdOk() (*int64, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *UpdateTierBlock1Program) SetId(v int64)`

SetId sets Id field to given value.


### GetName

`func (o *UpdateTierBlock1Program) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *UpdateTierBlock1Program) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *UpdateTierBlock1Program) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *UpdateTierBlock1Program) HasName() bool`

HasName returns a boolean if a field has been set.

### GetTitle

`func (o *UpdateTierBlock1Program) GetTitle() string`

GetTitle returns the Title field if non-nil, zero value otherwise.

### GetTitleOk

`func (o *UpdateTierBlock1Program) GetTitleOk() (*string, bool)`

GetTitleOk returns a tuple with the Title field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTitle

`func (o *UpdateTierBlock1Program) SetTitle(v string)`

SetTitle sets Title field to given value.

### HasTitle

`func (o *UpdateTierBlock1Program) HasTitle() bool`

HasTitle returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


