package pkg

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
)

// PipelineExecution represents a pipeline execution
type PipelineExecution struct {
	Count                      int    `json:"count"`
	LastPipelineExecutionId    string `json:"lastPipelineExecutionId"`
	LastPipelineExecutionName  string `json:"lastPipelineExecutionName"`
	LastDeployedAt            int64  `json:"lastDeployedAt"`
}

// InfrastructureGroup represents infrastructure grouping
type InfrastructureGroup struct {
	InfraIdentifier                     string              `json:"infraIdentifier"`
	InfraName                          string              `json:"infraName"`
	ClusterIdentifier                  string              `json:"clusterIdentifier"`
	AgentIdentifier                    string              `json:"agentIdentifier"`
	LastDeployedAt                     int64               `json:"lastDeployedAt"`
	InstanceGroupedByPipelineExecutionList []PipelineExecution `json:"instanceGroupedByPipelineExecutionList"`
}

// EnvironmentGroup represents environment grouping
type EnvironmentGroup struct {
	EnvId                        string                `json:"envId"`
	EnvName                      string                `json:"envName"`
	LastDeployedAt              int64                 `json:"lastDeployedAt"`
	InstanceGroupedByInfraList  []InfrastructureGroup `json:"instanceGroupedByInfraList"`
	InstanceGroupedByClusterList []interface{}        `json:"instanceGroupedByClusterList"`
}

// ArtifactGroup represents artifact grouping
type ArtifactGroup struct {
	ArtifactVersion                    string             `json:"artifactVersion"`
	ArtifactPath                       string             `json:"artifactPath"`
	Artifact                          string             `json:"artifact"`
	ArtifactLink                      string             `json:"artifactLink"`
	Latest                            bool               `json:"latest"`
	LastDeployedAt                    int64              `json:"lastDeployedAt"`
	InstanceGroupedByEnvironmentList  []EnvironmentGroup `json:"instanceGroupedByEnvironmentList"`
}

// ServiceGroup represents service grouping
type ServiceGroup struct {
	ServiceId                        string          `json:"serviceId"`
	ServiceName                      string          `json:"serviceName"`
	LastDeployedAt                   int64           `json:"lastDeployedAt"`
	InstanceGroupedByArtifactList    []ArtifactGroup `json:"instanceGroupedByArtifactList"`
}

// ActiveServiceInstancesResponse represents the API response for active service instances
type ActiveServiceInstancesResponse struct {
	Status string `json:"status"`
	Data   struct {
		InstanceGroupedByServiceList []ServiceGroup `json:"instanceGroupedByServiceList"`
		OrgIdentifier               string         `json:"orgIdentifier"`
		ProjectIdentifier           string         `json:"projectIdentifier"`
	} `json:"data"`
	MetaData      interface{} `json:"metaData"`
	CorrelationId string      `json:"correlationId"`
}

// GetActiveServiceInstances fetches active service instances for an environment
func (c *HarnessClient) GetActiveServiceInstances(environmentIdentifier, orgIdentifier, projectIdentifier string) ([]ServiceGroup, error) {
	// Build the URL with query parameters
	baseURL := fmt.Sprintf("%s/gateway/ng/api/environmentsV2/getActiveServiceInstancesForEnvironment", c.BaseURL)
	u, err := url.Parse(baseURL)
	if err != nil {
		return nil, fmt.Errorf("failed to parse URL: %w", err)
	}

	// Add query parameters
	q := u.Query()
	q.Set("routingId", c.AccountID)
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
	req.Header.Set("accept", "application/json")
	req.Header.Set("content-type", "application/json")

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
		// 404 likely means no active service instances found, return empty slice
		return []ServiceGroup{}, nil
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API request failed with status %d: %s", resp.StatusCode, string(body))
	}

	// Parse the response
	var activeServiceResponse ActiveServiceInstancesResponse
	if err := json.Unmarshal(body, &activeServiceResponse); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	// Check if the API returned an error status
	if activeServiceResponse.Status != "SUCCESS" && activeServiceResponse.Status != "" {
		return nil, fmt.Errorf("API returned error status: %s", activeServiceResponse.Status)
	}

	return activeServiceResponse.Data.InstanceGroupedByServiceList, nil
}
