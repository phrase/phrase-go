# ScreenshotUpdateParameters

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Branch** | **string** | specify the branch to use | [optional] 
**Name** | **string** | Display name of the screenshot. Must be unique within the project (case-insensitive). Must not be empty. Omit to leave unchanged. | [optional] 
**Description** | Pointer to **NullableString** | Description of the screenshot. Send an empty string or &#x60;null&#x60; to clear the value; omit the field to leave it unchanged. The Phrase CLI drops &#x60;null&#x60; values before sending, so use an empty string there. | [optional] 
**Filename** | [***os.File**](*os.File.md) | Ignored. The image file of an existing screenshot cannot be changed; delete the screenshot and create a new one instead. | [optional] 

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


