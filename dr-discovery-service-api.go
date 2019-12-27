package dr_discovery_service_api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"time"
)

type DrDiscoveryServiceApi struct {
	UUID        string `json:"uuid" form:"uuid" query:"uuid"`
	Alias       string `json:"alias" form:"alias" query:"alias"`
	AccessToken string `json:"access_token" form:"access_token" query:"access_token"`
	RegisterKey string `json:"register_key" form:"register_key" query:"register_key"`
	ServiceUrl  string `json:"data_service_url" form:"data_service_url" query:"data_service_url"`
}

type ServiceModel struct {
	UUID        string    `json:"uuid" form:"uuid" query:"uuid"`
	Active      bool      `json:"active" form:"active" query:"active"`
	Alias       string    `json:"alias" form:"alias" query:"alias"`
	AccessToken string    `json:"access_token" form:"access_token" query:"access_token"`
	LastCheckIn time.Time `json:"last_check_in" form:"last_check_in" query:"last_check_in"`
}

type ServiceRegisterForm struct {
	Alias       string `json:"alias" form:"alias" query:"alias"`
	RegisterKey string `json:"register_key" form:"register_key" query:"register_key"`
}

type ServiceCheckInForm struct {
	UUID        string    `json:"uuid" form:"uuid" query:"uuid"`
	AccessToken string    `json:"access_token" form:"access_token" query:"access_token"`
	SentTime    time.Time `json:"sent_time" form:"sent_time" query:"sent_time"`
}

type ServiceUnRegisterForm struct {
	UUID        string `json:"uuid" form:"uuid" query:"uuid"`
	AccessToken string `json:"access_token" form:"access_token" query:"access_token"`
}

type AllServicesResponse struct {
	Success      bool           `json:"success" form:"success" query:"success"`
	ErrorMessage string         `json:"error_message" form:"error_message" query:"error_message"`
	Services     []ServiceModel `json:"services" form:"services" query:"services"`
}

type ServiceRegistrationResponse struct {
	Success            bool   `json:"success" form:"success" query:"success"`
	ErrorMessage       string `json:"error_message" form:"error_message" query:"error_message"`
	ServiceUUID        string `json:"service_uuid" form:"service_uuid" query:"service_uuid"`
	ServiceAccessToken string `json:"service_access_token" form:"service_access_token" query:"service_access_token"`
}

type SuccessFailureApiResponse struct {
	Success      bool   `json:"success" form:"success" query:"success"`
	ErrorMessage string `json:"error_message" form:"error_message" query:"error_message"`
}

// @title Alkemi - Data Relay Discovery Service API
// @version 1.0
// @description This service provides and facilitates the service discovery

// @contact.name Alkemi
// @contact.url https://alkemi.network
// @contact.email dev@alkemi.ai

// @license.name Proprietary
// @license.url

// @host 127.0.0.1:7060
// @BasePath /
func CreateDrDiscoveryServiceApi(serviceUrl string, registerKey string, alias string) *DrDiscoveryServiceApi {

	return &DrDiscoveryServiceApi{
		ServiceUrl:  serviceUrl,
		Alias:       alias,
		RegisterKey: registerKey,
	}
}

// Register with the service registry godoc
// @Summary Registers a services with the service registry
// @Description Registers a services with the service registry
// @Accept  json
// @Produce  json
// @Tags Public
// @Param serviceRegisterForm body ServiceRegisterForm true "Service Register Form"
// @Success 200 {object} ServiceRegistrationResponse ""
// @Failure 200 {object} ServiceRegistrationResponse ""
// @Router /v1/action/register_service [post]
func (drDiscoveryServiceApi *DrDiscoveryServiceApi) RegisterService() (*ServiceRegistrationResponse, error) {

	serviceRegisterForm := ServiceRegisterForm{
		Alias:       drDiscoveryServiceApi.Alias,
		RegisterKey: drDiscoveryServiceApi.RegisterKey,
	}

	serviceRegisterFormMarshal, serviceRegisterFormMarshalError := json.Marshal(serviceRegisterForm)

	if serviceRegisterFormMarshalError != nil {
		return nil, serviceRegisterFormMarshalError
	}

	serviceRequestRequestResponse, serviceRegisterRequestResponseError := http.Post(drDiscoveryServiceApi.ServiceUrl+"/v1/action/register_service",
		"application/json", bytes.NewBuffer(serviceRegisterFormMarshal))

	if serviceRegisterRequestResponseError != nil {
		return nil, serviceRegisterRequestResponseError
	}

	defer func() {
		closeError := serviceRequestRequestResponse.Body.Close()

		if closeError != nil {

		}
	}()

	var serviceRegisterResponse ServiceRegistrationResponse

	decodeError := json.NewDecoder(serviceRequestRequestResponse.Body).Decode(&serviceRegisterResponse)

	if decodeError != nil {
		return nil, decodeError
	}

	if serviceRegisterResponse.Success == true {
		drDiscoveryServiceApi.UUID = serviceRegisterResponse.ServiceUUID
		drDiscoveryServiceApi.AccessToken = serviceRegisterResponse.ServiceAccessToken
	}

	return &serviceRegisterResponse, nil
}

// UnRegisters a service from the service registry godoc
// @Summary Removes a service from the service registry
// @Description Removes a service from the service registry
// @Accept  json
// @Produce  json
// @Tags Public
// @Param unRegisterServiceForm body ServiceUnRegisterForm true "Service UnRegister Form"
// @Success 200 {object} ServiceRegistrationResponse ""
// @Failure 200 {object} ServiceRegistrationResponse ""
// @Router /v1/action/unregister_service [post]
func (drDiscoveryServiceApi *DrDiscoveryServiceApi) UnRegisterService() (*SuccessFailureApiResponse, error) {

	unServiceRegisterForm := ServiceUnRegisterForm{
		UUID:        drDiscoveryServiceApi.UUID,
		AccessToken: drDiscoveryServiceApi.AccessToken,
	}

	unServiceRegisterFormMarshal, unServiceRegisterFormMarshalError := json.Marshal(unServiceRegisterForm)

	if unServiceRegisterFormMarshalError != nil {
		return nil, unServiceRegisterFormMarshalError
	}

	unServiceRequestRequestResponse, unServiceRegisterRequestResponseError := http.Post(drDiscoveryServiceApi.ServiceUrl+"/v1/action/unregister_service",
		"application/json", bytes.NewBuffer(unServiceRegisterFormMarshal))

	if unServiceRegisterRequestResponseError != nil {
		return nil, unServiceRegisterRequestResponseError
	}

	defer func() {
		closeError := unServiceRequestRequestResponse.Body.Close()

		if closeError != nil {

		}
	}()

	var successFailureApiResponse SuccessFailureApiResponse

	decodeError := json.NewDecoder(unServiceRequestRequestResponse.Body).Decode(&successFailureApiResponse)

	if decodeError != nil {
		return nil, decodeError
	}

	return &successFailureApiResponse, nil
}

// Retrieve list of current services godoc
// @Summary Returns a list of all current services that are active
// @Description Returns a list of all current services that are active
// @Accept  json
// @Produce  json
// @Tags Public
// @Success 200 {object} AllServicesResponse ""
// @Failure 200 {object} AllServicesResponse ""
// @Router /v1/action/retrieve_services [get]
func (drDiscoveryServiceApi *DrDiscoveryServiceApi) RetrieveAllServices() (*AllServicesResponse, error) {

	retrieveServicesRequestResponse, retrieveAllServicesRequestResponseError := http.Get(drDiscoveryServiceApi.ServiceUrl + "/v1/action/retrieve_services")

	if retrieveAllServicesRequestResponseError != nil {
		return nil, retrieveAllServicesRequestResponseError
	}

	defer func() {
		closeError := retrieveServicesRequestResponse.Body.Close()

		if closeError != nil {

		}
	}()

	var allServicesResponse AllServicesResponse

	decodeError := json.NewDecoder(retrieveServicesRequestResponse.Body).Decode(&allServicesResponse)

	if decodeError != nil {
		return nil, decodeError
	}

	return &allServicesResponse, nil
}

// Registered Service Checkin godoc
// @Summary Performs a checkin action for a specified service
// @Description Performs a checkin action for a specified service
// @Accept  json
// @Produce  json
// @Tags Public
// @Param serviceCheckInForm body ServiceCheckInForm true "Service CheckIn Form"
// @Success 200 {object} SuccessFailureApiResponse ""
// @Failure 200 {object} SuccessFailureApiResponse ""
// @Router /v1/action/service_check_in [post]
func (drDiscoveryServiceApi *DrDiscoveryServiceApi) CheckIn() (*SuccessFailureApiResponse, error) {

	serviceCheckInForm := ServiceCheckInForm{
		UUID:        drDiscoveryServiceApi.UUID,
		AccessToken: drDiscoveryServiceApi.AccessToken,
		SentTime:    time.Now().UTC(),
	}

	serviceCheckInFormMarshal, serviceCheckInFormMarshalError := json.Marshal(serviceCheckInForm)

	if serviceCheckInFormMarshalError != nil {
		return nil, serviceCheckInFormMarshalError
	}

	serviceCheckInRequestResponse, serviceCheckInRequestResponseError := http.Post(drDiscoveryServiceApi.ServiceUrl+"/v1/action/service_check_in",
		"application/json", bytes.NewBuffer(serviceCheckInFormMarshal))

	if serviceCheckInRequestResponseError != nil {
		return nil, serviceCheckInRequestResponseError
	}

	defer func() {
		closeError := serviceCheckInRequestResponse.Body.Close()

		if closeError != nil {

		}
	}()

	var successFailureApiResponse SuccessFailureApiResponse

	decodeError := json.NewDecoder(serviceCheckInRequestResponse.Body).Decode(&successFailureApiResponse)

	if decodeError != nil {
		return nil, decodeError
	}

	return &successFailureApiResponse, nil
}
