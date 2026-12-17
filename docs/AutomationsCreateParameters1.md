# AutomationsCreateParameters1

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Name** | **string** | name of the automation | [optional] 
**Trigger** | **string** |  | [optional] 
**ProjectIds** | **[]string** | List of project IDs to associate with the automation. Providing more than one project ID requires the &#x60;advanced_job_automation&#x60; plan feature; accounts without this feature receive a 422 response with error field &#x60;project_ids&#x60;.  | [optional] 
**JobTemplateId** | **string** | id of job template that the automation uses to create jobs from | [optional] 
**StatusFilters** | **[]string** | translation key statuses used to filter keys that are added to jobs | [optional] 
**Tags** | **[]string** | used to filter which keys are added to jobs | [optional] 
**CronSchedule** | **string** | along with time_zone, specifies when the scheduled automation is supposed to run | [optional] 
**MinimumKeyCount** | **int32** | Only for &#x60;schedule&#x60; automations. A scheduled run that would add fewer keys than this to a job is skipped; its event has &#x60;skip_reason: below_minimum_key_count&#x60;. Between 1 and 500000. Defaults to 1.  | [optional] 
**TimeZone** | **string** | along with cron_schedule, specifies when the scheduled automation is supposed to run | [optional] 
**JobOwnerId** | **string** | User ID of the job owner that newly created jobs are assigned to.  | [optional] 
**IncludeOnlyUpdatedLocales** | **bool** | When &#x60;true&#x60;, the automation only acts on locales that changed since its last run.  | [optional] 
**IncludeBranches** | **bool** | When true, the automation also runs against branches of the configured projects. The designated job owner must have permission to create jobs in branches for every configured project; otherwise the request is rejected with 403.  | [optional] 

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


