# TranslationCreateParameters

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Branch** | **string** | specify the branch to use | [optional] 
**LocaleId** | **string** | Locale. Can be the name or id of the locale. Preferred is id | [optional] 
**KeyId** | **string** | Key | [optional] 
**Content** | Pointer to **NullableString** | Translation content. Send an empty string or &#x60;null&#x60; to create the translation with empty content. The Phrase CLI drops &#x60;null&#x60; values before sending, so use an empty string there. | [optional] 
**PluralSuffix** | **string** | Plural suffix. Can be one of: zero, one, two, few, many, other. Must be specified if the key associated to the translation is pluralized. | [optional] 
**Unverified** | **bool** | Indicates whether translation is unverified. Part of the [Advanced Workflows](https://support.phrase.com/hc/en-us/articles/5784094755484) feature. | [optional] 
**Excluded** | **bool** | Indicates whether translation is excluded. | [optional] 
**Autotranslate** | **bool** | Indicates whether the translation should be auto-translated. Responses with status 422 if provided for translation within a non-default locale or the project does not have the Autopilot feature enabled. | [optional] 
**MinorChange** | **bool** | When &#x60;true&#x60;, the translation is marked as a minor edit and does not trigger downstream re-verification on the linked locales&#39; translations.  | [optional] 
**Reviewed** | **bool** | When &#x60;true&#x60; and the project&#39;s review workflow is enabled, the translation is created in the &#x60;reviewed&#x60; state.  | [optional] 

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


