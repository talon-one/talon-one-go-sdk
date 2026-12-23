# ExportJobDestination

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Type** | **string** | Identifies a local file destination. | 
**Compression** | Pointer to [**ExportJobDestinationCompression**](ExportJobDestinationCompression.md) |  | [optional] [default to EXPORTJOBDESTINATIONCOMPRESSION_NONE]
**Path** | **string** | Directory on the exporter host where the file is written. | 
**Bucket** | **string** | Amazon S3 bucket where the export is written. | 

## Methods

### NewExportJobDestination

`func NewExportJobDestination(type_ string, path string, bucket string, ) *ExportJobDestination`

NewExportJobDestination instantiates a new ExportJobDestination object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewExportJobDestinationWithDefaults

`func NewExportJobDestinationWithDefaults() *ExportJobDestination`

NewExportJobDestinationWithDefaults instantiates a new ExportJobDestination object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetType

`func (o *ExportJobDestination) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *ExportJobDestination) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *ExportJobDestination) SetType(v string)`

SetType sets Type field to given value.


### GetCompression

`func (o *ExportJobDestination) GetCompression() ExportJobDestinationCompression`

GetCompression returns the Compression field if non-nil, zero value otherwise.

### GetCompressionOk

`func (o *ExportJobDestination) GetCompressionOk() (*ExportJobDestinationCompression, bool)`

GetCompressionOk returns a tuple with the Compression field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCompression

`func (o *ExportJobDestination) SetCompression(v ExportJobDestinationCompression)`

SetCompression sets Compression field to given value.

### HasCompression

`func (o *ExportJobDestination) HasCompression() bool`

HasCompression returns a boolean if a field has been set.

### GetPath

`func (o *ExportJobDestination) GetPath() string`

GetPath returns the Path field if non-nil, zero value otherwise.

### GetPathOk

`func (o *ExportJobDestination) GetPathOk() (*string, bool)`

GetPathOk returns a tuple with the Path field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPath

`func (o *ExportJobDestination) SetPath(v string)`

SetPath sets Path field to given value.


### GetBucket

`func (o *ExportJobDestination) GetBucket() string`

GetBucket returns the Bucket field if non-nil, zero value otherwise.

### GetBucketOk

`func (o *ExportJobDestination) GetBucketOk() (*string, bool)`

GetBucketOk returns a tuple with the Bucket field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBucket

`func (o *ExportJobDestination) SetBucket(v string)`

SetBucket sets Bucket field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


