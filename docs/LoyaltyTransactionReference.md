# LoyaltyTransactionReference

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**TransactionUUID** | **string** | The identifier of the addition transaction in the loyalty ledger. | 
**Amount** | **float32** | The number of points deducted from this addition transaction. | 
**Created** | **time.Time** | The timestamp when the addition transaction was created. | 
**ExpiryDate** | Pointer to **time.Time** | The expiry date of the points in the addition transaction. This property is  returned only when the points have an expiry date.  | [optional] 

## Methods

### NewLoyaltyTransactionReference

`func NewLoyaltyTransactionReference(transactionUUID string, amount float32, created time.Time, ) *LoyaltyTransactionReference`

NewLoyaltyTransactionReference instantiates a new LoyaltyTransactionReference object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewLoyaltyTransactionReferenceWithDefaults

`func NewLoyaltyTransactionReferenceWithDefaults() *LoyaltyTransactionReference`

NewLoyaltyTransactionReferenceWithDefaults instantiates a new LoyaltyTransactionReference object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetTransactionUUID

`func (o *LoyaltyTransactionReference) GetTransactionUUID() string`

GetTransactionUUID returns the TransactionUUID field if non-nil, zero value otherwise.

### GetTransactionUUIDOk

`func (o *LoyaltyTransactionReference) GetTransactionUUIDOk() (*string, bool)`

GetTransactionUUIDOk returns a tuple with the TransactionUUID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTransactionUUID

`func (o *LoyaltyTransactionReference) SetTransactionUUID(v string)`

SetTransactionUUID sets TransactionUUID field to given value.


### GetAmount

`func (o *LoyaltyTransactionReference) GetAmount() float32`

GetAmount returns the Amount field if non-nil, zero value otherwise.

### GetAmountOk

`func (o *LoyaltyTransactionReference) GetAmountOk() (*float32, bool)`

GetAmountOk returns a tuple with the Amount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAmount

`func (o *LoyaltyTransactionReference) SetAmount(v float32)`

SetAmount sets Amount field to given value.


### GetCreated

`func (o *LoyaltyTransactionReference) GetCreated() time.Time`

GetCreated returns the Created field if non-nil, zero value otherwise.

### GetCreatedOk

`func (o *LoyaltyTransactionReference) GetCreatedOk() (*time.Time, bool)`

GetCreatedOk returns a tuple with the Created field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreated

`func (o *LoyaltyTransactionReference) SetCreated(v time.Time)`

SetCreated sets Created field to given value.


### GetExpiryDate

`func (o *LoyaltyTransactionReference) GetExpiryDate() time.Time`

GetExpiryDate returns the ExpiryDate field if non-nil, zero value otherwise.

### GetExpiryDateOk

`func (o *LoyaltyTransactionReference) GetExpiryDateOk() (*time.Time, bool)`

GetExpiryDateOk returns a tuple with the ExpiryDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExpiryDate

`func (o *LoyaltyTransactionReference) SetExpiryDate(v time.Time)`

SetExpiryDate sets ExpiryDate field to given value.

### HasExpiryDate

`func (o *LoyaltyTransactionReference) HasExpiryDate() bool`

HasExpiryDate returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


