# Alkemi | Discovery Service API

![GitHub package.json version](https://img.shields.io/github/package-json/v/project-alkemi/alkemi-protocol) ![Built with Go](https://img.shields.io/badge/go-12.9-skyblue?style=flat&logo=go) [![Read the Docs](https://img.shields.io/badge/docs-yes-brightgreen.svg?logo=confluence)](https://alkemi.atlassian.net/wiki/spaces/ARCH/pages/93946093/Discovery) ![Built with Swagger](https://img.shields.io/badge/swagger-2.0-red?style=flat&logo=swagger) [![The MIT License](https://img.shields.io/badge/license-MIT-orange.svg?style=flat-square&logo=read-the-docs)](http://opensource.org/licenses/MIT)

---

> This service provides and facilitates the service discovery

## Version: 1.0.0

**Contact information:**  
Alkemi  
https://alkemi.network  
dev@alkemi.ai  

**License:** MIT

### /v1/action/register_service

#### POST
##### Summary:

Registers a services with the service registry

##### Description:

Registers a services with the service registry

##### Parameters

| Name | Located in | Description | Required | Schema |
| ---- | ---------- | ----------- | -------- | ---- |
| serviceRegisterForm | body | Service Register Form | Yes | [ServiceRegisterForm](#serviceregisterform) |

##### Responses

| Code | Description | Schema |
| ---- | ----------- | ------ |
| 200 | OK | [dr_discovery_service_api.ServiceRegistrationResponse](#dr_discovery_service_api.serviceregistrationresponse) |

### /v1/action/retrieve_services

#### GET
##### Summary:

Returns a list of all current services that are active

##### Description:

Returns a list of all current services that are active

##### Responses

| Code | Description | Schema |
| ---- | ----------- | ------ |
| 200 | OK | [dr_discovery_service_api.AllServicesResponse](#dr_discovery_service_api.allservicesresponse) |

### /v1/action/service_check_in

#### POST
##### Summary:

Performs a checkin action for a specified service

##### Description:

Performs a checkin action for a specified service

##### Parameters

| Name | Located in | Description | Required | Schema |
| ---- | ---------- | ----------- | -------- | ---- |
| serviceCheckInForm | body | Service CheckIn Form | Yes | [ServiceCheckInForm](#servicecheckinform) |

##### Responses

| Code | Description | Schema |
| ---- | ----------- | ------ |
| 200 | OK | [dr_discovery_service_api.SuccessFailureApiResponse](#dr_discovery_service_api.successfailureapiresponse) |

### /v1/action/unregister_service

#### POST
##### Summary:

Removes a service from the service registry

##### Description:

Removes a service from the service registry

##### Parameters

| Name | Located in | Description | Required | Schema |
| ---- | ---------- | ----------- | -------- | ---- |
| unRegisterServiceForm | body | Service UnRegister Form | Yes | [ServiceUnRegisterForm](#serviceunregisterform) |

##### Responses

| Code | Description | Schema |
| ---- | ----------- | ------ |
| 200 | OK | [dr_discovery_service_api.ServiceRegistrationResponse](#dr_discovery_service_api.serviceregistrationresponse) |

### Models


#### dr_discovery_service_api.AllServicesResponse

| Name | Type | Description | Required |
| ---- | ---- | ----------- | -------- |
| error_message | string |  | No |
| services | [ [dr_discovery_service_api.ServiceModel](#dr_discovery_service_api.servicemodel) ] |  | No |
| success | boolean |  | No |

#### dr_discovery_service_api.ServiceModel

| Name | Type | Description | Required |
| ---- | ---- | ----------- | -------- |
| access_token | string |  | No |
| active | boolean |  | No |
| alias | string |  | No |
| last_check_in | string |  | No |
| uuid | string |  | No |

#### dr_discovery_service_api.ServiceRegistrationResponse

| Name | Type | Description | Required |
| ---- | ---- | ----------- | -------- |
| error_message | string |  | No |
| service_access_token | string |  | No |
| service_uuid | string |  | No |
| success | boolean |  | No |

#### dr_discovery_service_api.SuccessFailureApiResponse

| Name | Type | Description | Required |
| ---- | ---- | ----------- | -------- |
| error_message | string |  | No |
| success | boolean |  | No |
