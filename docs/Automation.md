# Automation

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | **string** |  | [optional] 
**Name** | **string** |  | [optional] 
**Status** | **string** |  | [optional] 
**Trigger** | **string** |  | [optional] 
**StatusFilters** | **[]string** | translation key statuses used to filter keys that are added to jobs | [optional] 
**ProjectId** | **string** |  | [optional] 
**ProjectIds** | **[]string** | All project IDs the automation applies to. Returned alongside the singular &#x60;project_id&#x60; for backwards compatibility. | [optional] 
**JobTemplateId** | **string** |  | [optional] 
**JobOwnerId** | Pointer to **NullableString** | User ID of the job owner that newly created jobs are assigned to. | [optional] 
**IncludeOnlyUpdatedLocales** | **bool** | When &#x60;true&#x60;, the automation only acts on locales that changed since its last run. | [optional] 
**IncludeBranches** | **bool** | When true, the automation targets branches of the configured projects in addition to the main project. Requires the designated job owner to have permission to create jobs in branches for every configured project.  | [optional] 
**Tags** | **[]string** |  | [optional] 
**CronSchedule** | **string** |  | [optional] 
**TimeZone** | **string** |  | [optional] 
**MinimumKeyCount** | Pointer to **NullableInt32** | Minimum number of keys a scheduled run needs to create a job. Only set for &#x60;schedule&#x60; automations. | [optional] 
**CreatedAt** | [**time.Time**](time.Time.md) |  | [optional] 
**UpdatedAt** | [**time.Time**](time.Time.md) |  | [optional] 

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


