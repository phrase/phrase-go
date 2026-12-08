# ProjectUpdateParameters

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AccountId** | **string** | (Optional) ID of an account the requesting user belongs to. Used only to disambiguate the request context; the project itself cannot be moved between accounts through this endpoint.  | [optional] 
**Name** | **string** | (Optional) Name of the project | [optional] 
**PointOfContact** | Pointer to **NullableString** | (Optional) User ID of the point of contact for the project. Pass &#x60;null&#x60; or an empty string to unset. The Phrase CLI drops &#x60;null&#x60; values before sending, so use an empty string there. | [optional] 
**MainFormat** | **string** | (Optional) Main file format specified by its API Extension name. Used for locale downloads if no format is specified. For API Extension names of available file formats see [Format Guide](https://support.phrase.com/hc/en-us/sections/6111343326364) or our [Formats API Endpoint](#formats). | [optional] 
**Media** | **string** | (Optional) Main technology stack used in the project. It affects for example the suggested placeholder style. Predefined values include: &#x60;Ruby&#x60;, &#x60;JavaScript&#x60;, &#x60;AngularJS&#x60;, &#x60;React&#x60;, &#x60;iOS&#x60;, &#x60;Android&#x60;, &#x60;Python&#x60;, &#x60;PHP&#x60;, &#x60;Java&#x60;, &#x60;Go&#x60;, &#x60;Windows Phone&#x60;, &#x60;Rails&#x60;, &#x60;Node.js&#x60;, &#x60;.NET&#x60;, &#x60;Django&#x60;, &#x60;Symfony&#x60;, &#x60;Yii Framework&#x60;, &#x60;Zend Framework&#x60;, &#x60;Apple App Store Description&#x60;, &#x60;Google Play Description&#x60;, but it can also take any other value. | [optional] 
**SharesTranslationMemory** | **bool** | (Optional) Indicates whether the project should share the account&#39;s translation memory | [optional] 
**TmIds** | **[]string** | List of TMS translation memory IDs, used to provide reference translations for the AI translation agent. | [optional] 
**TermBaseIds** | **[]string** | List of TMS term base IDs, used to ensure consistent terminology for the AI translation agent. | [optional] 
**ProjectImage** | [***os.File**](*os.File.md) | (Optional) Image to identify the project | [optional] 
**RemoveProjectImage** | **bool** | (Optional) Indicates whether the project image should be deleted. | [optional] 
**Workflow** | **string** | (Optional) Review Workflow. \&quot;simple\&quot; / \&quot;review\&quot;. [Read more](https://support.phrase.com/hc/en-us/articles/5784094755484) | [optional] 
**MachineTranslationEnabled** | **bool** | (Optional) Enable machine translation support in the project. Required for Pre-Translation | [optional] 
**EnableBranching** | **bool** | (Optional) Enable branching in the project | [optional] 
**ProtectMasterBranch** | **bool** | (Optional) Protect the master branch in project where branching is enabled | [optional] 
**EnableAllDataTypeTranslationKeysForTranslators** | **bool** | (Optional) Otherwise, translators are not allowed to edit translations other than strings | [optional] 
**EnableIcuMessageFormat** | **bool** | (Optional) We can validate and highlight your ICU messages. [Read more](https://support.phrase.com/hc/en-us/articles/5822319545116) | [optional] 
**ZeroPluralFormEnabled** | **bool** | (Optional) Displays the input fields for the &#39;ZERO&#39; plural form for every key as well although only some languages require the &#39;ZERO&#39; explicitly. | [optional] 
**AutotranslateEnabled** | **bool** | (Optional) Autopilot, requires machine_translation_enabled. [Read more](https://support.phrase.com/hc/en-us/articles/5822187934364) | [optional] 
**AutotranslateCheckNewTranslationKeys** | **bool** | (Optional) Requires autotranslate_enabled to be true | [optional] 
**AutotranslateCheckNewUploads** | **bool** | (Optional) Requires autotranslate_enabled to be true | [optional] 
**AutotranslateCheckNewLocales** | **bool** | (Optional) Requires autotranslate_enabled to be true | [optional] 
**AutotranslateMarkAsUnverified** | **bool** | (Optional) Requires autotranslate_enabled to be true | [optional] 
**AutotranslateUseMachineTranslation** | **bool** | (Optional) Requires autotranslate_enabled to be true | [optional] 
**AutotranslateUseTranslationMemory** | **bool** | (Optional) Requires autotranslate_enabled to be true | [optional] 
**AutotranslateOverwriteUnverifiedTranslations** | **bool** | (Optional) Requires autotranslate_enabled to be true | [optional] 
**FallbackForUnverifiedTranslations** | **bool** | (Optional) When enabled, the fallback locale&#39;s translation is used on export for unverified translations in addition to empty ones. Requires a fallback locale to be configured on the locale. | [optional] 
**DefaultEncoding** | **string** | (Optional) Sets the default encoding for Uploads. If you leave it empty, we will try to guess it automatically for you when you Upload a file. You can still override this value by setting the [&#x60;file_encoding&#x60;](/en/api/strings/uploads/upload-a-new-file) parameter for Uploads. | [optional] 
**PlaceholderStyles** | **[]string** | (Optional) List of placeholder styles enabled for the project. | [optional] 
**AutocompleteJobEnabled** | **bool** | (Optional) Enable autocomplete-job behavior so that newly created keys and locales are automatically added to in-progress jobs. | [optional] 
**JobLockingEnabled** | **bool** | (Optional) When enabled, translations are locked once a job moves into review. | [optional] 
**SmartSuggestEnabled** | **bool** | (Optional) Enable Smart Suggest for the project. | [optional] 
**SmartSuggestUseGlossary** | **bool** | (Optional) Allow Smart Suggest to source suggestions from the project glossary. | [optional] 
**SmartSuggestUseMachineTranslation** | **bool** | (Optional) Allow Smart Suggest to source suggestions from machine translation. | [optional] 
**TranslationKeysSortCollation** | **string** | (Optional) Collation used when sorting translation keys alphabetically. | [optional] 
**CldrVersion** | **string** | (Optional) CLDR plural-rule version used by the project. Pass &#x60;legacy&#x60; for pre-CLDR pluralization behaviour, or a CLDR version string such as &#x60;cldr48&#x60;. Also used as the default version for the ICU skeleton endpoint (&#x60;POST /icu/skeleton&#x60;) when its own &#x60;cldr_version&#x60; parameter is omitted. | [optional] 
**ContentGroupId** | Pointer to **NullableString** | Identifier of a Content group to connect to this project. Send an empty string to remove the content group. The group must be a user group within the account&#39;s organization; system groups are not allowed. Omitting this field leaves the content group unchanged. An unchanged value is not re-verified against Control Hub.  | [optional] 

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


