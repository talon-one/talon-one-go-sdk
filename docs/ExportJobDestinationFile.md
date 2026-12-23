# ExportJobDestinationFile

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Type** | **string** | Identifies a local file destination. | 
**Compression** | Pointer to [**ExportJobDestinationCompression**](ExportJobDestinationCompression.md) |  | [optional] [default to EXPORTJOBDESTINATIONCOMPRESSION_NONE]
**Path** | **string** | Directory on the exporter host where the file is written. | 

## Methods

### NewExportJobDestinationFile

`func NewExportJobDestinationFile(type_ string, path string, ) *ExportJobDestinationFile`

NewExportJobDestinationFile instantiates a new ExportJobDestinationFile object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewExportJobDestinationFileWithDefaults

`func NewExportJobDestinationFileWithDefaults() *ExportJobDestinationFile`

NewExportJobDestinationFileWithDefaults instantiates a new ExportJobDestinationFile object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetType

`func (o *ExportJobDestinationFile) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *ExportJobDestinationFile) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *ExportJobDestinationFile) SetType(v string)`

SetType sets Type field to given value.


### GetCompression

`func (o *ExportJobDestinationFile) GetCompression() ExportJobDestinationCompression`

GetCompression returns the Compression field if non-nil, zero value otherwise.

### GetCompressionOk

`func (o *ExportJobDestinationFile) GetCompressionOk() (*ExportJobDestinationCompression, bool)`

GetCompressionOk returns a tuple with the Compression field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCompression

`func (o *ExportJobDestinationFile) SetCompression(v ExportJobDestinationCompression)`

SetCompression sets Compression field to given value.

### HasCompression

`func (o *ExportJobDestinationFile) HasCompression() bool`

HasCompression returns a boolean if a field has been set.

### GetPath

`func (o *ExportJobDestinationFile) GetPath() string`

GetPath returns the Path field if non-nil, zero value otherwise.

### GetPathOk

`func (o *ExportJobDestinationFile) GetPathOk() (*string, bool)`

GetPathOk returns a tuple with the Path field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPath

`func (o *ExportJobDestinationFile) SetPath(v string)`

SetPath sets Path field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


