package cmd

import (
	"fmt"
	"os"
	"strings"

	"github.com/AlecAivazis/survey/v2"
	"github.com/mitchellh/go-homedir"
	"github.com/samarthsudarshan/go-cli-traceable-cd/pkg"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

const (
	defaultConfigFileLocation = ""
)

var cfgFile string

// rootCmd represents the base command when called without any subcommands
var rootCmd = &cobra.Command{
	Use:   "protect",
	Short: "CLI tool for Harness resource management",
	Long: `A CLI tool for navigating and managing Harness resources hierarchically.

Available Commands:
- navigate: Interactive hierarchical navigation through environments -> infrastructures -> services
- list-envs: List environments at the specified scope
- list-infras: List infrastructures for a specific environment
- list-services: List services at the specified scope

You can provide the token via the --token flag or you will be prompted to enter it securely.

Scope Levels:
- Account level: Provide only --account-id
- Organization level: Provide --account-id and --org  
- Project level: Provide --account-id, --org, and --project`,
	RunE: func(cmd *cobra.Command, args []string) error {
		// Get Harness configuration
		rootCmd, err := constructRootCommand(cmd, args)
		if err != nil {
			return err
		}

		fmt.Println("Harness Token: ", maskToken(rootCmd.harnessToken))
		fmt.Printf("Account ID: %s\n", rootCmd.accountID)
		if rootCmd.orgIdentifier != "" {
			fmt.Printf("Organization: %s\n", rootCmd.orgIdentifier)
		}
		if rootCmd.projectIdentifier != "" {
			fmt.Printf("Project: %s\n", rootCmd.projectIdentifier)
		}

		// Determine scope level
		var scope string
		if rootCmd.projectIdentifier != "" {
			scope = "project"
		} else if rootCmd.orgIdentifier != "" {
			scope = "organization"
		} else {
			scope = "account"
		}
		fmt.Printf("\nFetching environments at %s level...\n", scope)

		// Create Harness client
		client := pkg.NewHarnessClient(rootCmd.harnessToken, rootCmd.accountID)

		// If all three parameters are provided, show categorized view
		if rootCmd.orgIdentifier != "" && rootCmd.projectIdentifier != "" {
			return showCategorizedEnvironments(cmd, client, rootCmd.orgIdentifier, rootCmd.projectIdentifier)
		}

		// Otherwise, show single scope view
		environments, err := client.GetEnvironments(rootCmd.orgIdentifier, rootCmd.projectIdentifier)
		if err != nil {
			return fmt.Errorf("failed to fetch environments: %w", err)
		}

		// Display environments
		if len(environments) == 0 {
			fmt.Println("No environments found.")
		} else {
			fmt.Printf("\nFound %d environment(s):\n\n", len(environments))
			for i, env := range environments {
				fmt.Printf("%d. %s (%s)\n", i+1, env.Name, env.Identifier)
				if env.Description != "" {
					fmt.Printf("   Description: %s\n", env.Description)
				}
				fmt.Printf("   Type: %s\n", env.Type)
				if len(env.Tags) > 0 {
					fmt.Printf("   Tags: %v\n", env.Tags)
				}
				fmt.Println()
			}
		}

		return nil
	},
}

type rootCommand struct {
	harnessToken      string
	accountID         string
	orgIdentifier     string
	projectIdentifier string
}

func constructRootCommand(cmd *cobra.Command, args []string) (*rootCommand, error) {
	// Get Harness token from flag or prompt user
	harnessToken, err := cmd.Flags().GetString("token")
	if err != nil {
		return nil, err
	}

	// If token is not provided via flag, prompt the user
	if harnessToken == "" {
		harnessToken, err = promptForHarnessToken()
		if err != nil {
			return nil, err
		}
	}

	// Validate token is not empty
	if strings.TrimSpace(harnessToken) == "" {
		return nil, fmt.Errorf("harness token is required")
	}

	// Get required account ID
	accountID, err := cmd.Flags().GetString("account-id")
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(accountID) == "" {
		return nil, fmt.Errorf("account ID is required")
	}

	// Get optional organization identifier
	orgIdentifier, err := cmd.Flags().GetString("org")
	if err != nil {
		return nil, err
	}
	orgIdentifier = strings.TrimSpace(orgIdentifier)

	// Get optional project identifier
	projectIdentifier, err := cmd.Flags().GetString("project")
	if err != nil {
		return nil, err
	}
	projectIdentifier = strings.TrimSpace(projectIdentifier)

	return &rootCommand{
		harnessToken:      harnessToken,
		accountID:         accountID,
		orgIdentifier:     orgIdentifier,
		projectIdentifier: projectIdentifier,
	}, nil
}

// promptForHarnessToken prompts the user to enter their Harness user token
func promptForHarnessToken() (string, error) {
	var token string
	prompt := &survey.Password{
		Message: "Please enter your Harness user token:",
		Help:    "This token will be used to authenticate with Harness APIs. You can find your token in your Harness profile settings.",
	}

	err := survey.AskOne(prompt, &token)
	if err != nil {
		return "", fmt.Errorf("failed to get token input: %w", err)
	}

	return token, nil
}

// maskToken masks the token for display purposes, showing only the first 4 and last 4 characters
func maskToken(token string) string {
	if len(token) <= 8 {
		return strings.Repeat("*", len(token))
	}
	return token[:4] + strings.Repeat("*", len(token)-8) + token[len(token)-4:]
}

// showCategorizedEnvironments displays environments categorized by scope and allows selection
func showCategorizedEnvironments(cmd *cobra.Command, client *pkg.HarnessClient, orgIdentifier, projectIdentifier string) error {
	fmt.Println("\nFetching environments at all scope levels...")
	
	categorized, err := client.GetCategorizedEnvironments(orgIdentifier, projectIdentifier)
	if err != nil {
		return fmt.Errorf("failed to fetch categorized environments: %w", err)
	}

	// Display categorized environments
	fmt.Printf("\n=== ENVIRONMENT OVERVIEW ===\n\n")
	
	// Account level
	fmt.Printf("📊 ACCOUNT LEVEL (%d environments):\n", len(categorized.Account))
	if len(categorized.Account) > 0 {
		for i, env := range categorized.Account {
			fmt.Printf("  %d. %s (%s) - %s\n", i+1, env.Name, env.Identifier, env.Type)
		}
	} else {
		fmt.Println("  No environments found")
	}
	fmt.Println()
	
	// Organization level
	fmt.Printf("🏢 ORGANIZATION LEVEL - %s (%d environments):\n", orgIdentifier, len(categorized.Organization))
	if len(categorized.Organization) > 0 {
		for i, env := range categorized.Organization {
			fmt.Printf("  %d. %s (%s) - %s\n", i+1, env.Name, env.Identifier, env.Type)
		}
	} else {
		fmt.Println("  No environments found")
	}
	fmt.Println()
	
	// Project level
	fmt.Printf("📁 PROJECT LEVEL - %s/%s (%d environments):\n", orgIdentifier, projectIdentifier, len(categorized.Project))
	if len(categorized.Project) > 0 {
		for i, env := range categorized.Project {
			fmt.Printf("  %d. %s (%s) - %s\n", i+1, env.Name, env.Identifier, env.Type)
		}
	} else {
		fmt.Println("  No environments found")
	}
	fmt.Println()

	// Show summary of all environments across scopes
	totalEnvs := len(categorized.Account) + len(categorized.Organization) + len(categorized.Project)
	fmt.Printf("=== SUMMARY ===\n")
	fmt.Printf("Total environments across all scopes: %d\n", totalEnvs)
	fmt.Printf("- Account level: %d\n", len(categorized.Account))
	fmt.Printf("- Organization level: %d\n", len(categorized.Organization))
	fmt.Printf("- Project level: %d\n", len(categorized.Project))
	fmt.Println()

	// Show all selectable environments
	fmt.Printf("=== ALL SELECTABLE ENVIRONMENTS ===\n")
	envCount := 1
	
	// List all account environments
	if len(categorized.Account) > 0 {
		fmt.Printf("Account Level Environments:\n")
		for _, env := range categorized.Account {
			fmt.Printf("  %d. [Account] %s (%s) - %s\n", envCount, env.Name, env.Identifier, env.Type)
			envCount++
		}
		fmt.Println()
	}
	
	// List all organization environments
	if len(categorized.Organization) > 0 {
		fmt.Printf("Organization Level Environments:\n")
		for _, env := range categorized.Organization {
			fmt.Printf("  %d. [Organization] %s (%s) - %s\n", envCount, env.Name, env.Identifier, env.Type)
			envCount++
		}
		fmt.Println()
	}
	
	// List all project environments
	if len(categorized.Project) > 0 {
		fmt.Printf("Project Level Environments:\n")
		for _, env := range categorized.Project {
			fmt.Printf("  %d. [Project] %s (%s) - %s\n", envCount, env.Name, env.Identifier, env.Type)
			envCount++
		}
		fmt.Println()
	}

	// Check if we should skip interactive selection
	listOnly, _ := cmd.Flags().GetBool("list-only")
	if listOnly {
		fmt.Println("📋 List-only mode: Skipping interactive selection")
		return nil
	}

	// Check if we should test infrastructure for a specific environment
	testEnv, _ := cmd.Flags().GetString("test-env")
	if testEnv != "" {
		fmt.Printf("\n🧪 Testing infrastructure fetch for environment: %s\n", testEnv)
		return testInfrastructureFetch(client, testEnv, orgIdentifier, projectIdentifier)
	}

	// Check if we should test instances for a specific infrastructure
	testInfra, _ := cmd.Flags().GetString("test-infra")
	if testInfra != "" {
		fmt.Printf("\n🧪 Testing instance fetch for infrastructure: %s\n", testInfra)
		return testInstanceFetch(client, testInfra, orgIdentifier, projectIdentifier)
	}

	// Check if we should test service mappings
	testServices, _ := cmd.Flags().GetBool("test-services")
	if testServices {
		fmt.Printf("\n🧪 Testing service mappings fetch\n")
		return testServiceMappings(client)
	}

	// Check if we should test active service instances for a specific environment
	testActiveServices, _ := cmd.Flags().GetString("test-active-services")
	if testActiveServices != "" {
		fmt.Printf("\n🧪 Testing active service instances for environment: %s\n", testActiveServices)
		return testActiveServiceInstances(client, testActiveServices, orgIdentifier, projectIdentifier)
	}

	// Check if we should show categorized services
	showServices, _ := cmd.Flags().GetBool("show-services")
	if showServices {
		fmt.Printf("\n📋 Showing services at all scope levels\n")
		return showCategorizedServices(client, orgIdentifier, projectIdentifier)
	}

	// Check if we should show all resources (environments, infrastructures, services)
	showAllResourcesFlag, _ := cmd.Flags().GetBool("show-all-resources")
	if showAllResourcesFlag {
		fmt.Printf("\n🌐 Showing all resources at all scope levels\n")
		return showAllResourcesFunc(client, orgIdentifier, projectIdentifier)
	}

	// Prompt for environment selection
	return promptForEnvironmentSelection(categorized, client, orgIdentifier, projectIdentifier)
}

// testInfrastructureFetch tests infrastructure fetching for a specific environment
func testInfrastructureFetch(client *pkg.HarnessClient, envIdentifier, orgIdentifier, projectIdentifier string) error {
	fmt.Printf("Fetching infrastructures for environment: %s\n", envIdentifier)
	
	infrastructures, err := client.GetInfrastructures(envIdentifier, orgIdentifier, projectIdentifier)
	if err != nil {
		return fmt.Errorf("failed to fetch infrastructures: %w", err)
	}
	
	// Filter to only show Kubernetes infrastructures
	kubernetesInfras := pkg.FilterKubernetesInfrastructures(infrastructures)
	
	if len(kubernetesInfras) == 0 {
		if len(infrastructures) == 0 {
			fmt.Printf("❌ No infrastructures found in environment '%s'\n", envIdentifier)
		} else {
			fmt.Printf("❌ No Kubernetes infrastructures found in environment '%s' (found %d non-Kubernetes infrastructures)\n", envIdentifier, len(infrastructures))
		}
	} else {
		fmt.Printf("\n🏗️  Found %d Kubernetes infrastructure(s) in environment '%s':\n\n", len(kubernetesInfras), envIdentifier)
		for i, infra := range kubernetesInfras {
			fmt.Printf("%d. %s (%s)\n", i+1, infra.Name, infra.Identifier)
			if infra.Description != "" {
				fmt.Printf("   Description: %s\n", infra.Description)
			}
			if infra.DeploymentType != "" {
				fmt.Printf("   Deployment Type: %s\n", infra.DeploymentType)
			}
			if infra.Type != "" {
				fmt.Printf("   Type: %s\n", infra.Type)
			}
			fmt.Println()
		}
		if len(infrastructures) > len(kubernetesInfras) {
			fmt.Printf("ℹ️  Note: Filtered out %d non-Kubernetes infrastructure(s)\n", len(infrastructures)-len(kubernetesInfras))
		}
		
		// Prompt for infrastructure selection to view instances
		return promptForInfrastructureSelection(kubernetesInfras, client, envIdentifier, orgIdentifier, projectIdentifier)
	}
	
	return nil
}

// testInstanceFetch tests instance fetching for a specific infrastructure
func testInstanceFetch(client *pkg.HarnessClient, infraIdentifier, orgIdentifier, projectIdentifier string) error {
	fmt.Printf("Fetching instances for infrastructure: %s\n", infraIdentifier)
	
	instances, err := client.GetInstances(infraIdentifier, orgIdentifier, projectIdentifier)
	if err != nil {
		return fmt.Errorf("failed to fetch instances: %w", err)
	}
	
	if len(instances) == 0 {
		fmt.Printf("❌ No instances found in infrastructure '%s'\n", infraIdentifier)
	} else {
		fmt.Printf("\n🚀 Found %d instance(s) in infrastructure '%s':\n\n", len(instances), infraIdentifier)
		for i, instance := range instances {
			fmt.Printf("=== Instance %d ===\n", i+1)
			fmt.Printf("ID: %s\n", instance.ID)
			if instance.Name != "" {
				fmt.Printf("Name: %s\n", instance.Name)
			}
			if instance.Type != "" {
				fmt.Printf("Type: %s\n", instance.Type)
			}
			if instance.Status != "" {
				fmt.Printf("Status: %s\n", instance.Status)
			}
			if instance.HealthStatus != "" {
				fmt.Printf("Health Status: %s\n", instance.HealthStatus)
			}
			if instance.ServiceName != "" {
				fmt.Printf("Service: %s\n", instance.ServiceName)
			}
			if instance.ApplicationName != "" {
				fmt.Printf("Application: %s\n", instance.ApplicationName)
			}
			if instance.EnvironmentName != "" {
				fmt.Printf("Environment: %s (%s)\n", instance.EnvironmentName, instance.EnvironmentType)
			}
			if instance.PodName != "" {
				fmt.Printf("Pod Name: %s\n", instance.PodName)
			}
			if instance.Namespace != "" {
				fmt.Printf("Namespace: %s\n", instance.Namespace)
			}
			if instance.ContainerID != "" {
				fmt.Printf("Container ID: %s\n", instance.ContainerID)
			}
			if instance.HostName != "" {
				fmt.Printf("Host Name: %s\n", instance.HostName)
			}
			if instance.PublicDNS != "" {
				fmt.Printf("Public DNS: %s\n", instance.PublicDNS)
			}
			if instance.PrivateDNS != "" {
				fmt.Printf("Private DNS: %s\n", instance.PrivateDNS)
			}
			if instance.ArtifactName != "" {
				fmt.Printf("Artifact: %s (%s) - %s\n", instance.ArtifactName, instance.ArtifactType, instance.ArtifactVersion)
			}
			if instance.LastDeployedBy != "" {
				fmt.Printf("Last Deployed By: %s\n", instance.LastDeployedBy)
			}
			if instance.LastPipelineExecution != "" {
				fmt.Printf("Last Pipeline Execution: %s\n", instance.LastPipelineExecution)
			}
			if len(instance.Tags) > 0 {
				fmt.Printf("Tags: %v\n", instance.Tags)
			}
			if instance.LastDeployedAt > 0 {
				fmt.Printf("Last Deployed At: %d\n", instance.LastDeployedAt)
			}
			if instance.CreatedAt > 0 {
				fmt.Printf("Created At: %d\n", instance.CreatedAt)
			}
			fmt.Println()
		}
	}
	
	return nil
}

// testServiceMappings tests service mappings fetching
func testServiceMappings(client *pkg.HarnessClient) error {
	fmt.Println("Fetching service mappings...")
	
	serviceMappings, err := client.GetAllServiceMappings()
	if err != nil {
		return fmt.Errorf("failed to fetch service mappings: %w", err)
	}
	
	if len(serviceMappings) == 0 {
		fmt.Println("❌ No service mappings found")
	} else {
		fmt.Printf("\n🔗 Found %d service mapping(s):\n\n", len(serviceMappings))
		
		// Group services by infrastructure
		infraToServices := make(map[string][]pkg.ServiceMapping)
		for _, mapping := range serviceMappings {
			infraKey := fmt.Sprintf("%s (%s)", mapping.InfrastructureName, mapping.InfrastructureID)
			if infraKey == " ()" {
				infraKey = "Unknown Infrastructure"
			}
			infraToServices[infraKey] = append(infraToServices[infraKey], mapping)
		}
		
		// Display grouped by infrastructure
		for infraName, services := range infraToServices {
			fmt.Printf("🏗️  Infrastructure: %s\n", infraName)
			for i, service := range services {
				fmt.Printf("  %d. Service: %s", i+1, service.ServiceName)
				if service.ServiceID != "" {
					fmt.Printf(" (%s)", service.ServiceID)
				}
				fmt.Println()
				
				if service.ApplicationName != "" {
					fmt.Printf("     Application: %s\n", service.ApplicationName)
				}
				if service.EnvironmentName != "" {
					fmt.Printf("     Environment: %s\n", service.EnvironmentName)
				}
				if service.Namespace != "" {
					fmt.Printf("     Namespace: %s\n", service.Namespace)
				}
				if service.ReleaseName != "" {
					fmt.Printf("     Release: %s\n", service.ReleaseName)
				}
				if service.ClusterName != "" {
					fmt.Printf("     Cluster: %s\n", service.ClusterName)
				}
				if service.Region != "" {
					fmt.Printf("     Region: %s\n", service.Region)
				}
				if service.CloudProvider != "" {
					fmt.Printf("     Cloud Provider: %s\n", service.CloudProvider)
				}
				if service.DeploymentType != "" {
					fmt.Printf("     Deployment Type: %s\n", service.DeploymentType)
				}
				if service.Status != "" {
					fmt.Printf("     Status: %s\n", service.Status)
				}
				if service.HealthStatus != "" {
					fmt.Printf("     Health: %s\n", service.HealthStatus)
				}
				if service.Replicas > 0 {
					fmt.Printf("     Replicas: %d/%d\n", service.AvailableReplicas, service.Replicas)
				}
				if service.LastDeployedAt > 0 {
					fmt.Printf("     Last Deployed: %d\n", service.LastDeployedAt)
				}
				fmt.Println()
			}
			fmt.Println()
		}
		
		// Summary
		fmt.Printf("📊 Summary:\n")
		fmt.Printf("- Total Services: %d\n", len(serviceMappings))
		fmt.Printf("- Total Infrastructures: %d\n", len(infraToServices))
	}
	
	return nil
}

// testActiveServiceInstances tests active service instances fetching for a specific environment
func testActiveServiceInstances(client *pkg.HarnessClient, envIdentifier, orgIdentifier, projectIdentifier string) error {
	fmt.Printf("Fetching active service instances for environment: %s\n", envIdentifier)
	
	serviceGroups, err := client.GetActiveServiceInstances(envIdentifier, orgIdentifier, projectIdentifier)
	if err != nil {
		return fmt.Errorf("failed to fetch active service instances: %w", err)
	}
	
	if len(serviceGroups) == 0 {
		fmt.Printf("❌ No active service instances found in environment '%s'\n", envIdentifier)
	} else {
		fmt.Printf("\n🚀 Found %d active service(s) in environment '%s':\n\n", len(serviceGroups), envIdentifier)
		
		totalInstances := 0
		totalInfrastructures := make(map[string]bool)
		
		for i, serviceGroup := range serviceGroups {
			fmt.Printf("=== Service %d ===\n", i+1)
			fmt.Printf("Service: %s (%s)\n", serviceGroup.ServiceName, serviceGroup.ServiceId)
			fmt.Printf("Last Deployed At: %d\n", serviceGroup.LastDeployedAt)
			
			// Display artifacts
			for _, artifact := range serviceGroup.InstanceGroupedByArtifactList {
				if artifact.Artifact != "" || artifact.ArtifactVersion != "" {
					fmt.Printf("Artifact: %s", artifact.Artifact)
					if artifact.ArtifactVersion != "" {
						fmt.Printf(" (%s)", artifact.ArtifactVersion)
					}
					fmt.Println()
				}
				
				// Display environments
				for _, env := range artifact.InstanceGroupedByEnvironmentList {
					fmt.Printf("Environment: %s (%s)\n", env.EnvName, env.EnvId)
					
					// Display infrastructures
					for _, infra := range env.InstanceGroupedByInfraList {
						fmt.Printf("  Infrastructure: %s (%s)\n", infra.InfraName, infra.InfraIdentifier)
						totalInfrastructures[infra.InfraIdentifier] = true
						
						// Display pipeline executions
						for _, pipeline := range infra.InstanceGroupedByPipelineExecutionList {
							fmt.Printf("    Pipeline: %s (%s)\n", pipeline.LastPipelineExecutionName, pipeline.LastPipelineExecutionId)
							fmt.Printf("    Instance Count: %d\n", pipeline.Count)
							fmt.Printf("    Last Deployed: %d\n", pipeline.LastDeployedAt)
							totalInstances += pipeline.Count
						}
					}
				}
			}
			fmt.Println()
		}
		
		// Summary
		fmt.Printf("📊 Summary:\n")
		fmt.Printf("- Total Active Services: %d\n", len(serviceGroups))
		fmt.Printf("- Total Infrastructures: %d\n", len(totalInfrastructures))
		fmt.Printf("- Total Instances: %d\n", totalInstances)
	}
	
	return nil
}

// promptForEnvironmentSelection allows user to select an environment and view its infrastructures
func promptForEnvironmentSelection(categorized *pkg.CategorizedEnvironments, client *pkg.HarnessClient, orgIdentifier, projectIdentifier string) error {
	// Create a flat list of all environments with scope info
	type scopedEnv struct {
		env   pkg.Environment
		scope string
		index int
	}
	
	var allEnvs []scopedEnv
	
	// Add account environments
	for i, env := range categorized.Account {
		allEnvs = append(allEnvs, scopedEnv{env: env, scope: "Account", index: i + 1})
	}
	
	// Add organization environments
	for i, env := range categorized.Organization {
		allEnvs = append(allEnvs, scopedEnv{env: env, scope: "Organization", index: i + 1})
	}
	
	// Add project environments
	for i, env := range categorized.Project {
		allEnvs = append(allEnvs, scopedEnv{env: env, scope: "Project", index: i + 1})
	}
	
	if len(allEnvs) == 0 {
		fmt.Println("No environments available for selection.")
		return nil
	}
	
	// Create selection options
	var options []string
	for _, scopedEnv := range allEnvs {
		options = append(options, fmt.Sprintf("[%s] %s (%s) - %s", 
			scopedEnv.scope, scopedEnv.env.Name, scopedEnv.env.Identifier, scopedEnv.env.Type))
	}
	
	// Add exit option
	options = append(options, "Exit without selecting")
	
	var selectedIndex int
	prompt := &survey.Select{
		Message: "Select an environment to view its infrastructures:",
		Options: options,
	}
	
	err := survey.AskOne(prompt, &selectedIndex)
	if err != nil {
		return fmt.Errorf("failed to get environment selection: %w", err)
	}
	
	// Check if user selected exit
	if selectedIndex == len(options)-1 {
		fmt.Println("Exiting...")
		return nil
	}
	
	// Get selected environment
	selectedEnv := allEnvs[selectedIndex]
	fmt.Printf("\n🔍 Selected: [%s] %s (%s)\n", selectedEnv.scope, selectedEnv.env.Name, selectedEnv.env.Identifier)
	fmt.Println("Fetching infrastructures...")
	
	// Determine the scope parameters for infrastructure API call
	var infraOrgIdentifier, infraProjectIdentifier string
	
	// Based on the selected environment's scope, determine API parameters
	switch selectedEnv.scope {
	case "Account":
		// For account-level environments, use empty org and project
		infraOrgIdentifier = ""
		infraProjectIdentifier = ""
	case "Organization":
		// For org-level environments, use the org but empty project
		infraOrgIdentifier = orgIdentifier
		infraProjectIdentifier = ""
	case "Project":
		// For project-level environments, use both org and project
		infraOrgIdentifier = orgIdentifier
		infraProjectIdentifier = projectIdentifier
	}
	
	// Fetch infrastructures for the selected environment
	infrastructures, err := client.GetInfrastructures(selectedEnv.env.Identifier, infraOrgIdentifier, infraProjectIdentifier)
	if err != nil {
		return fmt.Errorf("failed to fetch infrastructures: %w", err)
	}
	
	// Filter to only show Kubernetes infrastructures
	kubernetesInfras := pkg.FilterKubernetesInfrastructures(infrastructures)
	
	// Display infrastructures
	if len(kubernetesInfras) == 0 {
		if len(infrastructures) == 0 {
			fmt.Printf("\n❌ No infrastructures found in environment '%s'\n", selectedEnv.env.Name)
		} else {
			fmt.Printf("\n❌ No Kubernetes infrastructures found in environment '%s' (found %d non-Kubernetes infrastructures)\n", selectedEnv.env.Name, len(infrastructures))
		}
	} else {
		fmt.Printf("\n🏗️  Found %d Kubernetes infrastructure(s) in environment '%s':\n\n", len(kubernetesInfras), selectedEnv.env.Name)
		for i, infra := range kubernetesInfras {
			fmt.Printf("%d. %s (%s)\n", i+1, infra.Name, infra.Identifier)
			if infra.Description != "" {
				fmt.Printf("   Description: %s\n", infra.Description)
			}
			if infra.DeploymentType != "" {
				fmt.Printf("   Deployment Type: %s\n", infra.DeploymentType)
			}
			if infra.Type != "" {
				fmt.Printf("   Type: %s\n", infra.Type)
			}
			if len(infra.Tags) > 0 {
				fmt.Printf("   Tags: %v\n", infra.Tags)
			}
			fmt.Println()
		}
		if len(infrastructures) > len(kubernetesInfras) {
			fmt.Printf("ℹ️  Note: Filtered out %d non-Kubernetes infrastructure(s)\n\n", len(infrastructures)-len(kubernetesInfras))
		}
		
		// Prompt for infrastructure selection to view instances
		return promptForInfrastructureSelection(kubernetesInfras, client, selectedEnv.env.Identifier, orgIdentifier, projectIdentifier)
	}
	
	return nil
}

// promptForInfrastructureSelection allows user to select an infrastructure and view its instances
func promptForInfrastructureSelection(infrastructures []pkg.Infrastructure, client *pkg.HarnessClient, environmentIdentifier, orgIdentifier, projectIdentifier string) error {
	if len(infrastructures) == 0 {
		fmt.Println("No infrastructures available for selection.")
		return nil
	}
	
	// Create selection options
	var options []string
	for _, infra := range infrastructures {
		options = append(options, fmt.Sprintf("%s (%s) - %s", infra.Name, infra.Identifier, infra.Type))
	}
	
	// Add exit option
	options = append(options, "Exit without selecting")
	
	var selectedIndex int
	prompt := &survey.Select{
		Message: "Select an infrastructure to view its instances:",
		Options: options,
	}
	
	err := survey.AskOne(prompt, &selectedIndex)
	if err != nil {
		return fmt.Errorf("failed to get infrastructure selection: %w", err)
	}
	
	// Check if user selected exit
	if selectedIndex == len(options)-1 {
		fmt.Println("Exiting...")
		return nil
	}
	
	// Get selected infrastructure
	selectedInfra := infrastructures[selectedIndex]
	fmt.Printf("\n🔍 Selected Infrastructure: %s (%s)\n", selectedInfra.Name, selectedInfra.Identifier)
	
	// First, get active service instances for the environment to map services to infrastructures
	fmt.Println("Fetching active services for environment...")
	serviceGroups, err := client.GetActiveServiceInstances(environmentIdentifier, orgIdentifier, projectIdentifier)
	if err != nil {
		fmt.Printf("Warning: Could not fetch active services: %v\n", err)
		serviceGroups = []pkg.ServiceGroup{} // Continue with empty list
	}
	
	// Filter services that belong to the selected infrastructure
	var servicesInInfra []pkg.ServiceGroup
	for _, serviceGroup := range serviceGroups {
		// Check if this service group has deployments in the selected infrastructure
		hasInfra := false
		for _, artifact := range serviceGroup.InstanceGroupedByArtifactList {
			for _, env := range artifact.InstanceGroupedByEnvironmentList {
				for _, infra := range env.InstanceGroupedByInfraList {
					if infra.InfraIdentifier == selectedInfra.Identifier {
						hasInfra = true
						break
					}
				}
				if hasInfra {
					break
				}
			}
			if hasInfra {
				break
			}
		}
		if hasInfra {
			servicesInInfra = append(servicesInInfra, serviceGroup)
		}
	}
	
	// Display services in the selected infrastructure
	if len(servicesInInfra) == 0 {
		fmt.Printf("\n❌ No active services found in infrastructure '%s'\n", selectedInfra.Name)
	} else {
		fmt.Printf("\n🚀 Found %d active service(s) in infrastructure '%s':\n\n", len(servicesInInfra), selectedInfra.Name)
		
		totalInstances := 0
		
		for i, serviceGroup := range servicesInInfra {
			fmt.Printf("=== Service %d ===\n", i+1)
			fmt.Printf("Service: %s (%s)\n", serviceGroup.ServiceName, serviceGroup.ServiceId)
			fmt.Printf("Last Deployed At: %d\n", serviceGroup.LastDeployedAt)
			
			// Display artifacts and their details for this infrastructure
			for _, artifact := range serviceGroup.InstanceGroupedByArtifactList {
				if artifact.Artifact != "" || artifact.ArtifactVersion != "" {
					fmt.Printf("Artifact: %s", artifact.Artifact)
					if artifact.ArtifactVersion != "" {
						fmt.Printf(" (%s)", artifact.ArtifactVersion)
					}
					fmt.Println()
				}
				
				// Display environments and infrastructures
				for _, env := range artifact.InstanceGroupedByEnvironmentList {
					for _, infra := range env.InstanceGroupedByInfraList {
						if infra.InfraIdentifier == selectedInfra.Identifier {
							fmt.Printf("Infrastructure: %s (%s)\n", infra.InfraName, infra.InfraIdentifier)
							
							// Display pipeline executions for this infrastructure
							for _, pipeline := range infra.InstanceGroupedByPipelineExecutionList {
								fmt.Printf("  Pipeline: %s (%s)\n", pipeline.LastPipelineExecutionName, pipeline.LastPipelineExecutionId)
								fmt.Printf("  Instance Count: %d\n", pipeline.Count)
								fmt.Printf("  Last Deployed: %d\n", pipeline.LastDeployedAt)
								totalInstances += pipeline.Count
							}
						}
					}
				}
			}
			fmt.Println()
		}
		
		// Summary
		fmt.Printf("📊 Summary for Infrastructure '%s':\n", selectedInfra.Name)
		fmt.Printf("- Active Services: %d\n", len(servicesInInfra))
		fmt.Printf("- Total Instances: %d\n", totalInstances)
	}
	
	return nil
}

// showCategorizedServices displays services categorized by scope
func showCategorizedServices(client *pkg.HarnessClient, orgIdentifier, projectIdentifier string) error {
	fmt.Println("Fetching services at all scope levels...")
	
	categorized, err := client.GetCategorizedServices(orgIdentifier, projectIdentifier)
	if err != nil {
		return fmt.Errorf("failed to fetch categorized services: %w", err)
	}

	// Display categorized services
	fmt.Printf("\n=== SERVICE OVERVIEW ===\n\n")
	
	// Account level
	fmt.Printf("📊 ACCOUNT LEVEL (%d services):\n", len(categorized.Account))
	if len(categorized.Account) > 0 {
		for i, service := range categorized.Account {
			fmt.Printf("  %d. %s (%s)\n", i+1, service.Name, service.Identifier)
			if service.Description != "" {
				fmt.Printf("     Description: %s\n", service.Description)
			}
		}
	} else {
		fmt.Println("  No services found")
	}
	fmt.Println()
	
	// Organization level
	if orgIdentifier != "" {
		fmt.Printf("🏢 ORGANIZATION LEVEL - %s (%d services):\n", orgIdentifier, len(categorized.Organization))
		if len(categorized.Organization) > 0 {
			for i, service := range categorized.Organization {
				fmt.Printf("  %d. %s (%s)\n", i+1, service.Name, service.Identifier)
				if service.Description != "" {
					fmt.Printf("     Description: %s\n", service.Description)
				}
			}
		} else {
			fmt.Println("  No services found")
		}
		fmt.Println()
	}
	
	// Project level
	if projectIdentifier != "" && orgIdentifier != "" {
		fmt.Printf("📁 PROJECT LEVEL - %s/%s (%d services):\n", orgIdentifier, projectIdentifier, len(categorized.Project))
		if len(categorized.Project) > 0 {
			for i, service := range categorized.Project {
				fmt.Printf("  %d. %s (%s)\n", i+1, service.Name, service.Identifier)
				if service.Description != "" {
					fmt.Printf("     Description: %s\n", service.Description)
				}
			}
		} else {
			fmt.Println("  No services found")
		}
		fmt.Println()
	}

	// Show summary
	totalServices := len(categorized.Account) + len(categorized.Organization) + len(categorized.Project)
	fmt.Printf("=== SUMMARY ===\n")
	fmt.Printf("Total services across all scopes: %d\n", totalServices)
	fmt.Printf("- Account level: %d\n", len(categorized.Account))
	if orgIdentifier != "" {
		fmt.Printf("- Organization level: %d\n", len(categorized.Organization))
	}
	if projectIdentifier != "" && orgIdentifier != "" {
		fmt.Printf("- Project level: %d\n", len(categorized.Project))
	}
	fmt.Println()

	return nil
}

// showAllResourcesFunc displays environments, infrastructures, and services at all scope levels
func showAllResourcesFunc(client *pkg.HarnessClient, orgIdentifier, projectIdentifier string) error {
	fmt.Println("Fetching all resources (environments, infrastructures, services) at all scope levels...")
	
	// Fetch environments
	envCategorized, err := client.GetCategorizedEnvironments(orgIdentifier, projectIdentifier)
	if err != nil {
		return fmt.Errorf("failed to fetch categorized environments: %w", err)
	}

	// Fetch services
	serviceCategorized, err := client.GetCategorizedServices(orgIdentifier, projectIdentifier)
	if err != nil {
		return fmt.Errorf("failed to fetch categorized services: %w", err)
	}

	// Display comprehensive overview
	fmt.Printf("\n=== COMPREHENSIVE RESOURCE OVERVIEW ===\n\n")
	
	// Account level resources
	fmt.Printf("📊 ACCOUNT LEVEL RESOURCES:\n")
	fmt.Printf("  Environments: %d\n", len(envCategorized.Account))
	fmt.Printf("  Services: %d\n", len(serviceCategorized.Account))
	fmt.Println()
	
	// Organization level resources
	if orgIdentifier != "" {
		fmt.Printf("🏢 ORGANIZATION LEVEL RESOURCES - %s:\n", orgIdentifier)
		fmt.Printf("  Environments: %d\n", len(envCategorized.Organization))
		fmt.Printf("  Services: %d\n", len(serviceCategorized.Organization))
		fmt.Println()
	}
	
	// Project level resources
	if projectIdentifier != "" && orgIdentifier != "" {
		fmt.Printf("📁 PROJECT LEVEL RESOURCES - %s/%s:\n", orgIdentifier, projectIdentifier)
		fmt.Printf("  Environments: %d\n", len(envCategorized.Project))
		fmt.Printf("  Services: %d\n", len(serviceCategorized.Project))
		fmt.Println()
	}

	// Final summary
	totalEnvs := len(envCategorized.Account) + len(envCategorized.Organization) + len(envCategorized.Project)
	totalServices := len(serviceCategorized.Account) + len(serviceCategorized.Organization) + len(serviceCategorized.Project)
	
	fmt.Printf("=== FINAL SUMMARY ===\n")
	fmt.Printf("Total Environments: %d\n", totalEnvs)
	fmt.Printf("Total Services: %d\n", totalServices)
	fmt.Printf("\nScope Distribution:\n")
	fmt.Printf("- Account: %d environments, %d services\n", len(envCategorized.Account), len(serviceCategorized.Account))
	if orgIdentifier != "" {
		fmt.Printf("- Organization: %d environments, %d services\n", len(envCategorized.Organization), len(serviceCategorized.Organization))
	}
	if projectIdentifier != "" && orgIdentifier != "" {
		fmt.Printf("- Project: %d environments, %d services\n", len(envCategorized.Project), len(serviceCategorized.Project))
	}

	return nil
}

// Execute runs the root command
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}

func init() {
	cobra.OnInitialize(initConfig)
	rootCmd.PersistentFlags().StringVar(
		&cfgFile,
		"config",
		defaultConfigFileLocation,
		"config file (default is $HOME/.protect.yaml)",
	)

	rootCmd.Flags().StringP(
		"token",
		"t",
		"",
		"Harness user token for API authentication (if not provided, you will be prompted)",
	)

	rootCmd.Flags().StringP(
		"account-id",
		"a",
		"",
		"Harness account identifier (required)",
	)
	rootCmd.MarkFlagRequired("account-id")

	rootCmd.Flags().StringP(
		"org",
		"o",
		"",
		"Harness organization identifier (optional - if provided, fetches org-level environments)",
	)

	rootCmd.Flags().StringP(
		"project",
		"p",
		"",
		"Harness project identifier (optional - if provided, fetches project-level environments)",
	)

	rootCmd.Flags().BoolP(
		"list-only",
		"l",
		false,
		"List environments without interactive selection",
	)

	rootCmd.Flags().String(
		"test-env",
		"",
		"Test infrastructure fetching for a specific environment identifier",
	)

	rootCmd.Flags().String(
		"test-infra",
		"",
		"Test instance fetching for a specific infrastructure identifier",
	)

	rootCmd.Flags().Bool(
		"test-services",
		false,
		"Test service mappings fetch for the account",
	)

	rootCmd.Flags().String(
		"test-active-services",
		"",
		"Test active service instances fetch for a specific environment identifier",
	)

	rootCmd.Flags().Bool(
		"show-services",
		false,
		"Show services at all scope levels (account, org, project)",
	)

	rootCmd.Flags().Bool(
		"show-all-resources",
		false,
		"Show all resources (environments, infrastructures, services) at all scope levels",
	)
}

// initConfig reads in config file and ENV variables if set.
func initConfig() {
	if cfgFile != "" {
		// Use config file from the flag.
		viper.SetConfigFile(cfgFile)
	} else {
		// Find home directory.
		home, err := homedir.Dir()
		if err != nil {
			fmt.Println(err)
			os.Exit(1)
		}

		// Search config in home directory with name ".protect" (without extension).
		viper.AddConfigPath(home)
		viper.SetConfigName(".protect")
	}

	viper.AutomaticEnv() // read in environment variables that match

	// If a config file is found, read it in.
	if err := viper.ReadInConfig(); err == nil {
		fmt.Println("Using config file:", viper.ConfigFileUsed())
	}
}
