# IntegrationHubExpiringPointsJobParams

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**LoyaltyProgramId** | **int64** | The ID of the loyalty program the job runs for. | 
**SubledgerId** | Pointer to **string** | The ID of the subledger the job runs for. When not set, the job runs for all subledgers. An empty string selects the main ledger.  | [optional] 
**MinimumPoints** | Pointer to **float32** | Only ledger entries with more than this number of points are included. Defaults to 0.  | [optional] [default to 0]
**After** | **time.Time** | The exclusive lower bound of the event window. | 
**Before** | **time.Time** | The inclusive upper bound of the event window. Must be later than &#x60;after&#x60;.  | 

## Methods

### NewIntegrationHubExpiringPointsJobParams

`func NewIntegrationHubExpiringPointsJobParams(loyaltyProgramId int64, after time.Time, before time.Time, ) *IntegrationHubExpiringPointsJobParams`

NewIntegrationHubExpiringPointsJobParams instantiates a new IntegrationHubExpiringPointsJobParams object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewIntegrationHubExpiringPointsJobParamsWithDefaults

`func NewIntegrationHubExpiringPointsJobParamsWithDefaults() *IntegrationHubExpiringPointsJobParams`

NewIntegrationHubExpiringPointsJobParamsWithDefaults instantiates a new IntegrationHubExpiringPointsJobParams object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetLoyaltyProgramId

`func (o *IntegrationHubExpiringPointsJobParams) GetLoyaltyProgramId() int64`

GetLoyaltyProgramId returns the LoyaltyProgramId field if non-nil, zero value otherwise.

### GetLoyaltyProgramIdOk

`func (o *IntegrationHubExpiringPointsJobParams) GetLoyaltyProgramIdOk() (*int64, bool)`

GetLoyaltyProgramIdOk returns a tuple with the LoyaltyProgramId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLoyaltyProgramId

`func (o *IntegrationHubExpiringPointsJobParams) SetLoyaltyProgramId(v int64)`

SetLoyaltyProgramId sets LoyaltyProgramId field to given value.


### GetSubledgerId

`func (o *IntegrationHubExpiringPointsJobParams) GetSubledgerId() string`

GetSubledgerId returns the SubledgerId field if non-nil, zero value otherwise.

### GetSubledgerIdOk

`func (o *IntegrationHubExpiringPointsJobParams) GetSubledgerIdOk() (*string, bool)`

GetSubledgerIdOk returns a tuple with the SubledgerId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSubledgerId

`func (o *IntegrationHubExpiringPointsJobParams) SetSubledgerId(v string)`

SetSubledgerId sets SubledgerId field to given value.

### HasSubledgerId

`func (o *IntegrationHubExpiringPointsJobParams) HasSubledgerId() bool`

HasSubledgerId returns a boolean if a field has been set.

### GetMinimumPoints

`func (o *IntegrationHubExpiringPointsJobParams) GetMinimumPoints() float32`

GetMinimumPoints returns the MinimumPoints field if non-nil, zero value otherwise.

### GetMinimumPointsOk

`func (o *IntegrationHubExpiringPointsJobParams) GetMinimumPointsOk() (*float32, bool)`

GetMinimumPointsOk returns a tuple with the MinimumPoints field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMinimumPoints

`func (o *IntegrationHubExpiringPointsJobParams) SetMinimumPoints(v float32)`

SetMinimumPoints sets MinimumPoints field to given value.

### HasMinimumPoints

`func (o *IntegrationHubExpiringPointsJobParams) HasMinimumPoints() bool`

HasMinimumPoints returns a boolean if a field has been set.

### GetAfter

`func (o *IntegrationHubExpiringPointsJobParams) GetAfter() time.Time`

GetAfter returns the After field if non-nil, zero value otherwise.

### GetAfterOk

`func (o *IntegrationHubExpiringPointsJobParams) GetAfterOk() (*time.Time, bool)`

GetAfterOk returns a tuple with the After field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAfter

`func (o *IntegrationHubExpiringPointsJobParams) SetAfter(v time.Time)`

SetAfter sets After field to given value.


### GetBefore

`func (o *IntegrationHubExpiringPointsJobParams) GetBefore() time.Time`

GetBefore returns the Before field if non-nil, zero value otherwise.

### GetBeforeOk

`func (o *IntegrationHubExpiringPointsJobParams) GetBeforeOk() (*time.Time, bool)`

GetBeforeOk returns a tuple with the Before field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBefore

`func (o *IntegrationHubExpiringPointsJobParams) SetBefore(v time.Time)`

SetBefore sets Before field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


