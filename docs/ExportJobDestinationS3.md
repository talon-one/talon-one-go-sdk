# ExportJobDestinationS3

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Type** | **string** | Identifies an Amazon S3 destination. | 
**Compression** | Pointer to [**ExportJobDestinationCompression**](ExportJobDestinationCompression.md) |  | [optional] [default to EXPORTJOBDESTINATIONCOMPRESSION_NONE]
**Bucket** | **string** | Amazon S3 bucket where the export is written. | 

## Methods

### NewExportJobDestinationS3

`func NewExportJobDestinationS3(type_ string, bucket string, ) *ExportJobDestinationS3`

NewExportJobDestinationS3 instantiates a new ExportJobDestinationS3 object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewExportJobDestinationS3WithDefaults

`func NewExportJobDestinationS3WithDefaults() *ExportJobDestinationS3`

NewExportJobDestinationS3WithDefaults instantiates a new ExportJobDestinationS3 object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetType

`func (o *ExportJobDestinationS3) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *ExportJobDestinationS3) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *ExportJobDestinationS3) SetType(v string)`

SetType sets Type field to given value.


### GetCompression

`func (o *ExportJobDestinationS3) GetCompression() ExportJobDestinationCompression`

GetCompression returns the Compression field if non-nil, zero value otherwise.

### GetCompressionOk

`func (o *ExportJobDestinationS3) GetCompressionOk() (*ExportJobDestinationCompression, bool)`

GetCompressionOk returns a tuple with the Compression field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCompression

`func (o *ExportJobDestinationS3) SetCompression(v ExportJobDestinationCompression)`

SetCompression sets Compression field to given value.

### HasCompression

`func (o *ExportJobDestinationS3) HasCompression() bool`

HasCompression returns a boolean if a field has been set.

### GetBucket

`func (o *ExportJobDestinationS3) GetBucket() string`

GetBucket returns the Bucket field if non-nil, zero value otherwise.

### GetBucketOk

`func (o *ExportJobDestinationS3) GetBucketOk() (*string, bool)`

GetBucketOk returns a tuple with the Bucket field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBucket

`func (o *ExportJobDestinationS3) SetBucket(v string)`

SetBucket sets Bucket field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


