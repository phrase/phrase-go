# ProjectDetails

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | **string** |  | [optional] 
**Name** | **string** |  | [optional] 
**Slug** | **string** |  | [optional] 
**MainFormat** | **string** |  | [optional] 
**ProjectImageUrl** | **string** |  | [optional] 
**Media** | **string** |  | [optional] 
**Account** | [**Account**](Account.md) |  | [optional] 
**Space** | [**Space1**](Space1.md) |  | [optional] 
**PointOfContact** | [**UserPreview**](UserPreview.md) |  | [optional] 
**CreatedAt** | [**time.Time**](time.Time.md) |  | [optional] 
**UpdatedAt** | [**time.Time**](time.Time.md) |  | [optional] 
**SharesTranslationMemory** | **bool** |  | [optional] 
**MachineTranslationEnabled** | **bool** |  | [optional] 
**ZeroPluralFormEnabled** | **bool** |  | [optional] 
**EnableAllDataTypeTranslationKeysForTranslators** | **bool** |  | [optional] 
**EnableIcuMessageFormat** | **bool** |  | [optional] 
**EnableBranching** | **bool** |  | [optional] 
**ProtectMasterBranch** | **bool** |  | [optional] 
**AutotranslateEnabled** | **bool** |  | [optional] 
**AutotranslateCheckNewTranslationKeys** | **bool** |  | [optional] 
**AutotranslateCheckNewUploads** | **bool** |  | [optional] 
**AutotranslateCheckNewLocales** | **bool** |  | [optional] 
**AutotranslateMarkAsUnverified** | **bool** |  | [optional] 
**AutotranslateUseMachineTranslation** | **bool** |  | [optional] 
**AutotranslateUseTranslationMemory** | **bool** |  | [optional] 
**AutotranslateOverwriteUnverifiedTranslations** | **bool** |  | [optional] 
**FallbackForUnverifiedTranslations** | **bool** |  | [optional] 
**AutocompleteJobEnabled** | **bool** |  | [optional] 
**DefaultEncoding** | **string** |  | [optional] 
**CldrVersion** | **string** |  | [optional] 
**TranslationKeysSortCollation** | **string** |  | [optional] 
**JobLockingEnabled** | **bool** |  | [optional] 
**PlaceholderStyles** | **[]string** |  | [optional] 
**Branch** | [**Branch**](Branch.md) |  | [optional] 
**Note** | [**Note**](Note.md) |  | [optional] 
**ContentGroupId** | Pointer to **NullableString** | Identifier of the Content group connected to this project. Returns null when no content group is set. For branch projects, the value is inherited from the main project.  | [optional] 

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


