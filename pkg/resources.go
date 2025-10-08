package pkg

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"
)

// HarnessClient represents a client for interacting with Harness APIs
type HarnessClient struct {
	BaseURL   string
	APIKey    string
	AccountID string
	Client    *http.Client
}

// Environment represents a Harness environment
type Environment struct {
	Identifier        string            `json:"identifier"`
	Name              string            `json:"name"`
	Description       string            `json:"description"`
	Type              string            `json:"type"`
	Tags              map[string]string `json:"tags"`
	Color             string            `json:"color"`
	OrgIdentifier     string            `json:"orgIdentifier"`
	ProjectIdentifier string            `json:"projectIdentifier"`
	AccountID         string            `json:"accountId"`
}

// CategorizedEnvironments holds environments organized by scope
type CategorizedEnvironments struct {
	Account      []Environment
	Organization []Environment
	Project      []Environment
}

// Infrastructure represents a Harness infrastructure
type Infrastructure struct {
	Identifier            string            `json:"identifier"`
	Name                  string            `json:"name"`
	Description           string            `json:"description"`
	Type                  string            `json:"type"`
	DeploymentType        string            `json:"deploymentType"`
	EnvironmentIdentifier string            `json:"environmentRef"`
	Tags                  map[string]string `json:"tags"`
	OrgIdentifier         string            `json:"orgIdentifier"`
	ProjectIdentifier     string            `json:"projectIdentifier"`
	AccountID             string            `json:"accountId"`
}

// InfrastructureWrapper wraps the infrastructure data as returned by the API
type InfrastructureWrapper struct {
	Infrastructure Infrastructure `json:"infrastructure"`
	CreatedAt      int64          `json:"createdAt"`
}

// InfrastructureResponse represents the API response for infrastructures
type InfrastructureResponse struct {
	Status string `json:"status"`
	Data   struct {
		Content       []InfrastructureWrapper `json:"content"`
		PageIndex     int                     `json:"pageIndex"`
		PageSize      int                     `json:"pageSize"`
		TotalItems    int                     `json:"totalItems"`
		TotalPages    int                     `json:"totalPages"`
		PageItemCount int                     `json:"pageItemCount"`
		Empty         bool                    `json:"empty"`
	} `json:"data"`
	MetaData      interface{} `json:"metaData"`
	CorrelationId string      `json:"correlationId"`
}

// EnvironmentWrapper wraps the environment data as returned by the API
type EnvironmentWrapper struct {
	Environment Environment `json:"environment"`
	CreatedAt   int64       `json:"createdAt"`
}

// EnvironmentResponse represents the API response for environments
type EnvironmentResponse struct {
	Status string `json:"status"`
	Data   struct {
		Content       []EnvironmentWrapper `json:"content"`
		PageIndex     int                  `json:"pageIndex"`
		PageSize      int                  `json:"pageSize"`
		TotalItems    int                  `json:"totalItems"`
		TotalPages    int                  `json:"totalPages"`
		PageItemCount int                  `json:"pageItemCount"`
		Empty         bool                 `json:"empty"`
	} `json:"data"`
	MetaData      interface{} `json:"metaData"`
	CorrelationId string      `json:"correlationId"`
}

// NewHarnessClient creates a new Harness API client
func NewHarnessClient(apiKey, accountID string) *HarnessClient {
	return &HarnessClient{
		BaseURL:   "https://app.harness.io",
		APIKey:    apiKey,
		AccountID: accountID,
		Client: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// GetEnvironments fetches environments from Harness
func (c *HarnessClient) GetEnvironments(orgIdentifier, projectIdentifier string) ([]Environment, error) {
	// Build the URL with query parameters
	baseURL := fmt.Sprintf("%s/ng/api/environmentsV2", c.BaseURL)
	u, err := url.Parse(baseURL)
	if err != nil {
		return nil, fmt.Errorf("failed to parse URL: %w", err)
	}

	// Add query parameters
	q := u.Query()
	q.Set("page", "0")
	q.Set("size", "100")
	q.Set("accountIdentifier", c.AccountID)

	// Only add org and project identifiers if they are provided
	if orgIdentifier != "" {
		q.Set("orgIdentifier", orgIdentifier)
	}
	if projectIdentifier != "" {
		q.Set("projectIdentifier", projectIdentifier)
	}

	u.RawQuery = q.Encode()

	// Create the request
	req, err := http.NewRequest("GET", u.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	// Add headers
	req.Header.Set("x-api-key", c.APIKey)
	req.Header.Set("Content-Type", "application/json")

	// Make the request
	resp, err := c.Client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to make request: %w", err)
	}
	defer resp.Body.Close()

	// Read the response body
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	// Check for non-200 status codes
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API request failed with status %d: %s", resp.StatusCode, string(body))
	}

	// Parse the response
	var envResponse EnvironmentResponse
	if err := json.Unmarshal(body, &envResponse); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	// Check if the API returned an error status
	if envResponse.Status != "SUCCESS" {
		return nil, fmt.Errorf("API returned error status: %s", envResponse.Status)
	}

	// Extract environments from wrappers
	environments := make([]Environment, len(envResponse.Data.Content))
	for i, wrapper := range envResponse.Data.Content {
		environments[i] = wrapper.Environment
	}

	return environments, nil
}

// GetCategorizedEnvironments fetches environments at all scope levels for comparison
func (c *HarnessClient) GetCategorizedEnvironments(orgIdentifier, projectIdentifier string) (*CategorizedEnvironments, error) {
	result := &CategorizedEnvironments{}

	// Fetch account-level environments
	accountEnvs, err := c.GetEnvironments("", "")
	if err != nil {
		return nil, fmt.Errorf("failed to fetch account environments: %w", err)
	}
	result.Account = accountEnvs

	// Fetch organization-level environments
	if orgIdentifier != "" {
		orgEnvs, err := c.GetEnvironments(orgIdentifier, "")
		if err != nil {
			return nil, fmt.Errorf("failed to fetch organization environments: %w", err)
		}
		result.Organization = orgEnvs
	}

	// Fetch project-level environments
	if projectIdentifier != "" && orgIdentifier != "" {
		projectEnvs, err := c.GetEnvironments(orgIdentifier, projectIdentifier)
		if err != nil {
			return nil, fmt.Errorf("failed to fetch project environments: %w", err)
		}
		result.Project = projectEnvs
	}

	return result, nil
}

// GetInfrastructures fetches infrastructures for a given environment
func (c *HarnessClient) GetInfrastructures(environmentIdentifier, orgIdentifier, projectIdentifier string) ([]Infrastructure, error) {
	// Build the URL with query parameters
	baseURL := fmt.Sprintf("%s/ng/api/infrastructures", c.BaseURL)
	u, err := url.Parse(baseURL)
	if err != nil {
		return nil, fmt.Errorf("failed to parse URL: %w", err)
	}

	// Add query parameters
	q := u.Query()
	q.Set("page", "0")
	q.Set("size", "100")
	q.Set("accountIdentifier", c.AccountID)
	q.Set("environmentIdentifier", environmentIdentifier)

	// Only add org and project identifiers if they are provided
	if orgIdentifier != "" {
		q.Set("orgIdentifier", orgIdentifier)
	}
	if projectIdentifier != "" {
		q.Set("projectIdentifier", projectIdentifier)
	}

	u.RawQuery = q.Encode()

	// Create the request
	req, err := http.NewRequest("GET", u.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	// Add headers
	req.Header.Set("x-api-key", c.APIKey)
	req.Header.Set("Content-Type", "application/json")

	// Make the request
	resp, err := c.Client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to make request: %w", err)
	}
	defer resp.Body.Close()

	// Read the response body
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	// Check for non-200 status codes
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API request failed with status %d: %s", resp.StatusCode, string(body))
	}

	// Parse the response
	var infraResponse InfrastructureResponse
	if err := json.Unmarshal(body, &infraResponse); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	// Check if the API returned an error status
	if infraResponse.Status != "SUCCESS" {
		return nil, fmt.Errorf("API returned error status: %s", infraResponse.Status)
	}

	// Extract infrastructures from wrappers
	infrastructures := make([]Infrastructure, len(infraResponse.Data.Content))
	for i, wrapper := range infraResponse.Data.Content {
		infrastructures[i] = wrapper.Infrastructure
	}

	return infrastructures, nil
}

// IsKubernetesInfrastructure checks if an infrastructure is Kubernetes-related
func IsKubernetesInfrastructure(infraType string) bool {
	kubernetesTypes := []string{
		"KubernetesDirect",
		"KubernetesGcp",
		"KubernetesAzure",
		"KubernetesAws",
		"KubernetesRancher",
	}

	for _, kType := range kubernetesTypes {
		if infraType == kType {
			return true
		}
	}
	return false
}

// FilterKubernetesInfrastructures filters infrastructures to only include Kubernetes types
func FilterKubernetesInfrastructures(infrastructures []Infrastructure) []Infrastructure {
	var filtered []Infrastructure
	for _, infra := range infrastructures {
		if IsKubernetesInfrastructure(infra.Type) {
			filtered = append(filtered, infra)
		}
	}
	return filtered
}

// Instance represents a Harness instance running in infrastructure
type Instance struct {
	ID                    string            `json:"id"`
	Name                  string            `json:"name"`
	Type                  string            `json:"type"`
	InfrastructureID      string            `json:"infrastructureId"`
	ApplicationID         string            `json:"applicationId"`
	ApplicationName       string            `json:"applicationName"`
	ServiceID             string            `json:"serviceId"`
	ServiceName           string            `json:"serviceName"`
	EnvironmentID         string            `json:"environmentId"`
	EnvironmentName       string            `json:"environmentName"`
	EnvironmentType       string            `json:"environmentType"`
	LastDeployedAt        int64             `json:"lastDeployedAt"`
	LastDeployedBy        string            `json:"lastDeployedBy"`
	LastPipelineExecution string            `json:"lastPipelineExecution"`
	ArtifactName          string            `json:"artifactName"`
	ArtifactType          string            `json:"artifactType"`
	ArtifactVersion       string            `json:"artifactVersion"`
	Status                string            `json:"status"`
	HealthStatus          string            `json:"healthStatus"`
	Tags                  map[string]string `json:"tags"`
	PodName               string            `json:"podName"`
	Namespace             string            `json:"namespace"`
	ContainerID           string            `json:"containerId"`
	HostName              string            `json:"hostName"`
	PublicDNS             string            `json:"publicDns"`
	PrivateDNS            string            `json:"privateDns"`
	CreatedAt             int64             `json:"createdAt"`
	DeletedAt             int64             `json:"deletedAt"`
}

// InstanceResponse represents the API response for instances
type InstanceResponse struct {
	Status   string     `json:"status"`
	Data     []Instance `json:"data"`
	MetaData struct {
		Total  int `json:"total"`
		Offset int `json:"offset"`
		Limit  int `json:"limit"`
	} `json:"metaData"`
}

// GetInstances fetches instances running in a given infrastructure
func (c *HarnessClient) GetInstances(infrastructureID, orgIdentifier, projectIdentifier string) ([]Instance, error) {
	// Build the URL with query parameters
	baseURL := fmt.Sprintf("%s/api/instances", c.BaseURL)
	u, err := url.Parse(baseURL)
	if err != nil {
		return nil, fmt.Errorf("failed to parse URL: %w", err)
	}

	// Add query parameters
	q := u.Query()
	q.Set("infrastructureID", infrastructureID)
	q.Set("offset", "0")
	q.Set("limit", "100")
	q.Set("desc", "true")

	// Only add org and project identifiers if they are provided
	if orgIdentifier != "" {
		q.Set("orgIdentifier", orgIdentifier)
	}
	if projectIdentifier != "" {
		q.Set("projectIdentifier", projectIdentifier)
	}

	u.RawQuery = q.Encode()

	// Create the request
	req, err := http.NewRequest("GET", u.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	// Add headers - note the different header format for instances API
	req.Header.Set("x-api-key", c.APIKey)
	req.Header.Set("Harness-Account", c.AccountID)
	req.Header.Set("Content-Type", "application/json")

	// Make the request
	resp, err := c.Client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to make request: %w", err)
	}
	defer resp.Body.Close()

	// Read the response body
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	// Check for non-200 status codes
	if resp.StatusCode == http.StatusNotFound {
		// 404 likely means no instances found, return empty slice
		return []Instance{}, nil
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API request failed with status %d: %s", resp.StatusCode, string(body))
	}

	// Parse the response
	var instanceResponse InstanceResponse
	if err := json.Unmarshal(body, &instanceResponse); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	// Check if the API returned an error status
	if instanceResponse.Status != "SUCCESS" && instanceResponse.Status != "" {
		return nil, fmt.Errorf("API returned error status: %s", instanceResponse.Status)
	}

	return instanceResponse.Data, nil
}

// ServiceMappingRequest represents a request for service mapping
type ServiceMappingRequest struct {
	Namespace   string `json:"namespace"`
	ReleaseName string `json:"release_name"`
}

// ServiceMapping represents a service and its infrastructure mapping
type ServiceMapping struct {
	ServiceName        string `json:"serviceName"`
	ServiceID          string `json:"serviceId"`
	ApplicationName    string `json:"applicationName"`
	ApplicationID      string `json:"applicationId"`
	EnvironmentName    string `json:"environmentName"`
	EnvironmentID      string `json:"environmentId"`
	InfrastructureName string `json:"infrastructureName"`
	InfrastructureID   string `json:"infrastructureId"`
	Namespace          string `json:"namespace"`
	ReleaseName        string `json:"releaseName"`
	ClusterName        string `json:"clusterName"`
	Region             string `json:"region"`
	CloudProvider      string `json:"cloudProvider"`
	DeploymentType     string `json:"deploymentType"`
	LastDeployedAt     int64  `json:"lastDeployedAt"`
	Status             string `json:"status"`
	HealthStatus       string `json:"healthStatus"`
	Replicas           int    `json:"replicas"`
	AvailableReplicas  int    `json:"availableReplicas"`
}

// ServiceMappingResponse represents the API response for service mappings
type ServiceMappingResponse struct {
	Status   string           `json:"status"`
	Data     []ServiceMapping `json:"data"`
	MetaData interface{}      `json:"metaData"`
}

// GetServiceMappings fetches service mappings for given namespaces and releases
func (c *HarnessClient) GetServiceMappings(requests []ServiceMappingRequest) ([]ServiceMapping, error) {
	// Build the URL
	baseURL := fmt.Sprintf("%s/v1/kubernetes/releases/service-mapping", c.BaseURL)

	var req *http.Request
	var err error

	if len(requests) > 0 {
		// Marshal the request body
		requestBody, err := json.Marshal(requests)
		if err != nil {
			return nil, fmt.Errorf("failed to marshal request: %w", err)
		}

		// Create the request with body
		req, err = http.NewRequest("GET", baseURL, bytes.NewBuffer(requestBody))
		if err != nil {
			return nil, fmt.Errorf("failed to create request: %w", err)
		}
	} else {
		// Create the request without body
		req, err = http.NewRequest("GET", baseURL, nil)
		if err != nil {
			return nil, fmt.Errorf("failed to create request: %w", err)
		}
	}

	// Add headers
	req.Header.Set("x-api-key", c.APIKey)
	req.Header.Set("Harness-Account", c.AccountID)
	req.Header.Set("Content-Type", "application/json")

	// Make the request
	resp, err := c.Client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to make request: %w", err)
	}
	defer resp.Body.Close()

	// Read the response body
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	// Check for non-200 status codes
	if resp.StatusCode == http.StatusNotFound {
		// 404 likely means no service mappings found, return empty slice
		return []ServiceMapping{}, nil
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API request failed with status %d: %s", resp.StatusCode, string(body))
	}

	// Parse the response
	var serviceMappingResponse ServiceMappingResponse
	if err := json.Unmarshal(body, &serviceMappingResponse); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	// Check if the API returned an error status
	if serviceMappingResponse.Status != "SUCCESS" && serviceMappingResponse.Status != "" {
		return nil, fmt.Errorf("API returned error status: %s", serviceMappingResponse.Status)
	}

	return serviceMappingResponse.Data, nil
}

// GetAllServiceMappings fetches service mappings without any request data
func (c *HarnessClient) GetAllServiceMappings() ([]ServiceMapping, error) {
	// Build the URL
	baseURL := fmt.Sprintf("%s/v1/kubernetes/releases/service-mapping", c.BaseURL)

	// Create the request without any body
	req, err := http.NewRequest("GET", baseURL, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	// Add headers
	req.Header.Set("x-api-key", c.APIKey)
	req.Header.Set("Harness-Account", c.AccountID)
	req.Header.Set("Content-Type", "application/json")

	// Make the request
	resp, err := c.Client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to make request: %w", err)
	}
	defer resp.Body.Close()

	// Read the response body
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	// Check for non-200 status codes
	if resp.StatusCode == http.StatusNotFound {
		// 404 likely means no service mappings found, return empty slice
		return []ServiceMapping{}, nil
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API request failed with status %d: %s", resp.StatusCode, string(body))
	}

	// Parse the response
	var serviceMappingResponse ServiceMappingResponse
	if err := json.Unmarshal(body, &serviceMappingResponse); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	// Check if the API returned an error status
	if serviceMappingResponse.Status != "SUCCESS" && serviceMappingResponse.Status != "" {
		return nil, fmt.Errorf("API returned error status: %s", serviceMappingResponse.Status)
	}

	return serviceMappingResponse.Data, nil
}

// Service represents a Harness service
type Service struct {
	Identifier        string            `json:"identifier"`
	Name              string            `json:"name"`
	Description       string            `json:"description"`
	Tags              map[string]string `json:"tags"`
	OrgIdentifier     string            `json:"orgIdentifier"`
	ProjectIdentifier string            `json:"projectIdentifier"`
	AccountID         string            `json:"accountId"`
}

// CategorizedServices holds services organized by scope
type CategorizedServices struct {
	Account      []Service
	Organization []Service
	Project      []Service
}

// ServiceWrapper wraps the service data as returned by the API
type ServiceWrapper struct {
	Service   Service `json:"service"`
	CreatedAt int64   `json:"createdAt"`
}

// ServiceResponse represents the API response for services
type ServiceResponse struct {
	Status string `json:"status"`
	Data   struct {
		Content       []ServiceWrapper `json:"content"`
		PageIndex     int              `json:"pageIndex"`
		PageSize      int              `json:"pageSize"`
		TotalItems    int              `json:"totalItems"`
		TotalPages    int              `json:"totalPages"`
		PageItemCount int              `json:"pageItemCount"`
		Empty         bool             `json:"empty"`
	} `json:"data"`
	MetaData      interface{} `json:"metaData"`
	CorrelationId string      `json:"correlationId"`
}

// GetServices fetches services from Harness
func (c *HarnessClient) GetServices(orgIdentifier, projectIdentifier string) ([]Service, error) {
	// Build the URL with query parameters
	baseURL := fmt.Sprintf("%s/ng/api/servicesV2", c.BaseURL)
	u, err := url.Parse(baseURL)
	if err != nil {
		return nil, fmt.Errorf("failed to parse URL: %w", err)
	}

	// Add query parameters
	q := u.Query()
	q.Set("page", "0")
	q.Set("size", "100")
	q.Set("accountIdentifier", c.AccountID)

	// Only add org and project identifiers if they are provided
	if orgIdentifier != "" {
		q.Set("orgIdentifier", orgIdentifier)
	}
	if projectIdentifier != "" {
		q.Set("projectIdentifier", projectIdentifier)
	}

	u.RawQuery = q.Encode()

	// Create the request
	req, err := http.NewRequest("GET", u.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	// Add headers
	req.Header.Set("x-api-key", c.APIKey)
	req.Header.Set("Content-Type", "application/json")

	// Make the request
	resp, err := c.Client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to make request: %w", err)
	}
	defer resp.Body.Close()

	// Read the response body
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	// Check for non-200 status codes
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API request failed with status %d: %s", resp.StatusCode, string(body))
	}

	// Parse the response
	var serviceResponse ServiceResponse
	if err := json.Unmarshal(body, &serviceResponse); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	// Check if the API returned an error status
	if serviceResponse.Status != "SUCCESS" {
		return nil, fmt.Errorf("API returned error status: %s", serviceResponse.Status)
	}

	// Extract services from wrappers
	services := make([]Service, len(serviceResponse.Data.Content))
	for i, wrapper := range serviceResponse.Data.Content {
		services[i] = wrapper.Service
	}

	return services, nil
}

// GetCategorizedServices fetches services at all scope levels for comparison
func (c *HarnessClient) GetCategorizedServices(orgIdentifier, projectIdentifier string) (*CategorizedServices, error) {
	result := &CategorizedServices{}

	// Fetch account-level services
	accountServices, err := c.GetServices("", "")
	if err != nil {
		return nil, fmt.Errorf("failed to fetch account services: %w", err)
	}
	result.Account = accountServices

	// Fetch organization-level services
	if orgIdentifier != "" {
		orgServices, err := c.GetServices(orgIdentifier, "")
		if err != nil {
			return nil, fmt.Errorf("failed to fetch organization services: %w", err)
		}
		result.Organization = orgServices
	}

	// Fetch project-level services
	if projectIdentifier != "" && orgIdentifier != "" {
		projectServices, err := c.GetServices(orgIdentifier, projectIdentifier)
		if err != nil {
			return nil, fmt.Errorf("failed to fetch project services: %w", err)
		}
		result.Project = projectServices
	}

	return result, nil
}
