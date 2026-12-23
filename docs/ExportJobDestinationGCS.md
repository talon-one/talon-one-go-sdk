# ExportJobDestinationGCS

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Type** | **string** | Identifies a Google Cloud Storage destination. | 
**Compression** | Pointer to [**ExportJobDestinationCompression**](ExportJobDestinationCompression.md) |  | [optional] [default to EXPORTJOBDESTINATIONCOMPRESSION_NONE]
**Bucket** | **string** | Google Cloud Storage bucket where the export is written. | 

## Methods

### NewExportJobDestinationGCS

`func NewExportJobDestinationGCS(type_ string, bucket string, ) *ExportJobDestinationGCS`

NewExportJobDestinationGCS instantiates a new ExportJobDestinationGCS object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewExportJobDestinationGCSWithDefaults

`func NewExportJobDestinationGCSWithDefaults() *ExportJobDestinationGCS`

NewExportJobDestinationGCSWithDefaults instantiates a new ExportJobDestinationGCS object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetType

`func (o *ExportJobDestinationGCS) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *ExportJobDestinationGCS) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *ExportJobDestinationGCS) SetType(v string)`

SetType sets Type field to given value.


### GetCompression

`func (o *ExportJobDestinationGCS) GetCompression() ExportJobDestinationCompression`

GetCompression returns the Compression field if non-nil, zero value otherwise.

### GetCompressionOk

`func (o *ExportJobDestinationGCS) GetCompressionOk() (*ExportJobDestinationCompression, bool)`

GetCompressionOk returns a tuple with the Compression field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCompression

`func (o *ExportJobDestinationGCS) SetCompression(v ExportJobDestinationCompression)`

SetCompression sets Compression field to given value.

### HasCompression

`func (o *ExportJobDestinationGCS) HasCompression() bool`

HasCompression returns a boolean if a field has been set.

### GetBucket

`func (o *ExportJobDestinationGCS) GetBucket() string`

GetBucket returns the Bucket field if non-nil, zero value otherwise.

### GetBucketOk

`func (o *ExportJobDestinationGCS) GetBucketOk() (*string, bool)`

GetBucketOk returns a tuple with the Bucket field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBucket

`func (o *ExportJobDestinationGCS) SetBucket(v string)`

SetBucket sets Bucket field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


