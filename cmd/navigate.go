package cmd

import (
	"fmt"
	"strings"

	"github.com/AlecAivazis/survey/v2"
	"github.com/samarthsudarshan/go-cli-traceable-cd/pkg"
	"github.com/spf13/cobra"
)

// navigateCmd represents the navigate command for hierarchical navigation
var navigateCmd = &cobra.Command{
	Use:   "navigate",
	Short: "Navigate through Harness resources hierarchically",
	Long: `Navigate through Harness resources in a hierarchical manner:
1. List environments at the specified scope level
2. Select an environment to view its infrastructures
3. Select an infrastructure to view its services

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

		fmt.Println("🚀 Harness Hierarchical Navigator")
		fmt.Println("================================")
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
		fmt.Printf("Scope: %s level\n\n", scope)

		// Create Harness client
		client := pkg.NewHarnessClient(rootCmd.harnessToken, rootCmd.accountID)

		// Start the hierarchical navigation
		return startHierarchicalNavigation(client, rootCmd.orgIdentifier, rootCmd.projectIdentifier)
	},
}

// listEnvsCmd represents the list-envs command
var listEnvsCmd = &cobra.Command{
	Use:   "list-envs",
	Short: "List environments at the specified scope",
	Long: `List environments at the specified scope level:
- Account level: Provide only --account-id
- Organization level: Provide --account-id and --org  
- Project level: Provide --account-id, --org, and --project`,
	RunE: func(cmd *cobra.Command, args []string) error {
		// Get Harness configuration
		rootCmd, err := constructRootCommand(cmd, args)
		if err != nil {
			return err
		}

		// Create Harness client
		client := pkg.NewHarnessClient(rootCmd.harnessToken, rootCmd.accountID)

		// Fetch environments
		environments, err := client.GetEnvironments(rootCmd.orgIdentifier, rootCmd.projectIdentifier)
		if err != nil {
			return fmt.Errorf("failed to fetch environments: %w", err)
		}

		// Display environments
		displayEnvironments(environments, rootCmd.orgIdentifier, rootCmd.projectIdentifier)
		return nil
	},
}

// listInfrasCmd represents the list-infras command
var listInfrasCmd = &cobra.Command{
	Use:   "list-infras [environment-id]",
	Short: "List infrastructures for a specific environment",
	Long: `List infrastructures for a specific environment.
Requires an environment identifier as an argument.`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		environmentID := args[0]

		// Get Harness configuration
		rootCmd, err := constructRootCommand(cmd, args)
		if err != nil {
			return err
		}

		// Create Harness client
		client := pkg.NewHarnessClient(rootCmd.harnessToken, rootCmd.accountID)

		// Fetch infrastructures
		infrastructures, err := client.GetInfrastructures(environmentID, rootCmd.orgIdentifier, rootCmd.projectIdentifier)
		if err != nil {
			return fmt.Errorf("failed to fetch infrastructures: %w", err)
		}

		// Display infrastructures
		displayInfrastructures(infrastructures, environmentID)
		return nil
	},
}

// listServicesCmd represents the list-services command
var listServicesCmd = &cobra.Command{
	Use:   "list-services",
	Short: "List services at the specified scope",
	Long: `List services at the specified scope level:
- Account level: Provide only --account-id
- Organization level: Provide --account-id and --org  
- Project level: Provide --account-id, --org, and --project`,
	RunE: func(cmd *cobra.Command, args []string) error {
		// Get Harness configuration
		rootCmd, err := constructRootCommand(cmd, args)
		if err != nil {
			return err
		}

		// Create Harness client
		client := pkg.NewHarnessClient(rootCmd.harnessToken, rootCmd.accountID)

		// Fetch services
		services, err := client.GetServices(rootCmd.orgIdentifier, rootCmd.projectIdentifier)
		if err != nil {
			return fmt.Errorf("failed to fetch services: %w", err)
		}

		// Display services
		displayServices(services, rootCmd.orgIdentifier, rootCmd.projectIdentifier)
		return nil
	},
}

func init() {
	// Add navigate command and its subcommands to root
	rootCmd.AddCommand(navigateCmd)
	rootCmd.AddCommand(listEnvsCmd)
	rootCmd.AddCommand(listInfrasCmd)
	rootCmd.AddCommand(listServicesCmd)

	// Add flags for all commands
	for _, cmd := range []*cobra.Command{navigateCmd, listEnvsCmd, listInfrasCmd, listServicesCmd} {
		cmd.Flags().StringP("token", "t", "", "Harness user token (PAT)")
		cmd.Flags().StringP("account-id", "a", "", "Harness account ID (required)")
		cmd.Flags().StringP("org", "o", "", "Organization identifier (optional)")
		cmd.Flags().StringP("project", "p", "", "Project identifier (optional)")
		cmd.MarkFlagRequired("account-id")
	}
}

// startHierarchicalNavigation starts the interactive hierarchical navigation
func startHierarchicalNavigation(client *pkg.HarnessClient, orgIdentifier, projectIdentifier string) error {
	for {
		// Step 1: List and select environment
		selectedEnv, err := selectEnvironment(client, orgIdentifier, projectIdentifier)
		if err != nil {
			return err
		}
		if selectedEnv == nil {
			fmt.Println("👋 Goodbye!")
			return nil
		}

		// Step 2: List and select infrastructure
		selectedInfra, err := selectInfrastructure(client, selectedEnv, orgIdentifier, projectIdentifier)
		if err != nil {
			return err
		}
		if selectedInfra == nil {
			continue // Go back to environment selection
		}

		// Step 3: Show services for the selected infrastructure
		err = showServicesForInfrastructure(client, selectedEnv, selectedInfra, orgIdentifier, projectIdentifier)
		if err != nil {
			return err
		}

		// Ask if user wants to continue
		var continueNav bool
		prompt := &survey.Confirm{
			Message: "Do you want to navigate to another environment?",
			Default: true,
		}
		err = survey.AskOne(prompt, &continueNav)
		if err != nil {
			return fmt.Errorf("failed to get continuation choice: %w", err)
		}
		if !continueNav {
			fmt.Println("👋 Goodbye!")
			break
		}
	}
	return nil
}

// selectEnvironment allows user to select an environment
func selectEnvironment(client *pkg.HarnessClient, orgIdentifier, projectIdentifier string) (*pkg.Environment, error) {
	fmt.Println("\n🌍 STEP 1: Select Environment")
	fmt.Println("=============================")

	// Fetch environments
	environments, err := client.GetEnvironments(orgIdentifier, projectIdentifier)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch environments: %w", err)
	}

	if len(environments) == 0 {
		fmt.Println("❌ No environments found at this scope level.")
		return nil, nil
	}

	// Display environments
	displayEnvironments(environments, orgIdentifier, projectIdentifier)

	// Create selection options
	var options []string
	for _, env := range environments {
		options = append(options, fmt.Sprintf("%s (%s) - %s", env.Name, env.Identifier, env.Type))
	}
	options = append(options, "🚪 Exit")

	var selectedIndex int
	prompt := &survey.Select{
		Message: "Select an environment:",
		Options: options,
	}

	err = survey.AskOne(prompt, &selectedIndex)
	if err != nil {
		return nil, fmt.Errorf("failed to get environment selection: %w", err)
	}

	// Check if user selected exit
	if selectedIndex == len(options)-1 {
		return nil, nil
	}

	selectedEnv := &environments[selectedIndex]
	fmt.Printf("\n✅ Selected Environment: %s (%s)\n", selectedEnv.Name, selectedEnv.Identifier)
	return selectedEnv, nil
}

// selectInfrastructure allows user to select an infrastructure
func selectInfrastructure(client *pkg.HarnessClient, env *pkg.Environment, orgIdentifier, projectIdentifier string) (*pkg.Infrastructure, error) {
	fmt.Printf("\n🏗️  STEP 2: Select Infrastructure for Environment '%s'\n", env.Name)
	fmt.Println("================================================")

	// Determine scope parameters for infrastructure API call
	var infraOrgIdentifier, infraProjectIdentifier string
	if env.ProjectIdentifier != "" {
		infraOrgIdentifier = env.OrgIdentifier
		infraProjectIdentifier = env.ProjectIdentifier
	} else if env.OrgIdentifier != "" {
		infraOrgIdentifier = env.OrgIdentifier
		infraProjectIdentifier = ""
	} else {
		infraOrgIdentifier = ""
		infraProjectIdentifier = ""
	}

	// Fetch infrastructures
	infrastructures, err := client.GetInfrastructures(env.Identifier, infraOrgIdentifier, infraProjectIdentifier)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch infrastructures: %w", err)
	}

	// Filter to only show Kubernetes infrastructures
	kubernetesInfras := pkg.FilterKubernetesInfrastructures(infrastructures)

	if len(kubernetesInfras) == 0 {
		if len(infrastructures) == 0 {
			fmt.Printf("❌ No infrastructures found in environment '%s'\n", env.Name)
		} else {
			fmt.Printf("❌ No Kubernetes infrastructures found in environment '%s' (found %d non-Kubernetes infrastructures)\n", env.Name, len(infrastructures))
		}
		return nil, nil
	}

	// Display infrastructures
	displayInfrastructures(kubernetesInfras, env.Identifier)

	// Create selection options
	var options []string
	for _, infra := range kubernetesInfras {
		options = append(options, fmt.Sprintf("%s (%s) - %s", infra.Name, infra.Identifier, infra.Type))
	}
	options = append(options, "🔙 Back to environment selection")

	var selectedIndex int
	prompt := &survey.Select{
		Message: "Select an infrastructure:",
		Options: options,
	}

	err = survey.AskOne(prompt, &selectedIndex)
	if err != nil {
		return nil, fmt.Errorf("failed to get infrastructure selection: %w", err)
	}

	// Check if user selected back
	if selectedIndex == len(options)-1 {
		return nil, nil
	}

	selectedInfra := &kubernetesInfras[selectedIndex]
	fmt.Printf("\n✅ Selected Infrastructure: %s (%s)\n", selectedInfra.Name, selectedInfra.Identifier)
	return selectedInfra, nil
}

// showServicesForInfrastructure shows services running on the selected infrastructure
func showServicesForInfrastructure(client *pkg.HarnessClient, env *pkg.Environment, infra *pkg.Infrastructure, orgIdentifier, projectIdentifier string) error {
	fmt.Printf("\n🚀 STEP 3: Services in Infrastructure '%s'\n", infra.Name)
	fmt.Println("==========================================")

	// Determine scope parameters for service API call
	var serviceOrgIdentifier, serviceProjectIdentifier string
	if env.ProjectIdentifier != "" {
		serviceOrgIdentifier = env.OrgIdentifier
		serviceProjectIdentifier = env.ProjectIdentifier
	} else if env.OrgIdentifier != "" {
		serviceOrgIdentifier = env.OrgIdentifier
		serviceProjectIdentifier = ""
	} else {
		serviceOrgIdentifier = ""
		serviceProjectIdentifier = ""
	}

	// Get active service instances for the environment
	serviceGroups, err := client.GetActiveServiceInstances(env.Identifier, serviceOrgIdentifier, serviceProjectIdentifier)
	if err != nil {
		fmt.Printf("Warning: Could not fetch active services: %v\n", err)
		return nil
	}

	// Filter services that belong to the selected infrastructure
	var servicesInInfra []pkg.ServiceGroup
	for _, serviceGroup := range serviceGroups {
		hasInfra := false
		for _, artifact := range serviceGroup.InstanceGroupedByArtifactList {
			for _, envGroup := range artifact.InstanceGroupedByEnvironmentList {
				for _, infraGroup := range envGroup.InstanceGroupedByInfraList {
					if infraGroup.InfraIdentifier == infra.Identifier {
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

	// Display services
	if len(servicesInInfra) == 0 {
		fmt.Printf("❌ No active services found in infrastructure '%s'\n", infra.Name)
	} else {
		fmt.Printf("Found %d active service(s) in infrastructure '%s':\n\n", len(servicesInInfra), infra.Name)

		totalInstances := 0
		for i, serviceGroup := range servicesInInfra {
			fmt.Printf("🔹 Service %d: %s (%s)\n", i+1, serviceGroup.ServiceName, serviceGroup.ServiceId)

			// Count instances for this service in this infrastructure
			serviceInstances := 0
			for _, artifact := range serviceGroup.InstanceGroupedByArtifactList {
				if artifact.Artifact != "" || artifact.ArtifactVersion != "" {
					fmt.Printf("   📦 Artifact: %s", artifact.Artifact)
					if artifact.ArtifactVersion != "" {
						fmt.Printf(" (%s)", artifact.ArtifactVersion)
					}
					fmt.Println()
				}

				for _, envGroup := range artifact.InstanceGroupedByEnvironmentList {
					for _, infraGroup := range envGroup.InstanceGroupedByInfraList {
						if infraGroup.InfraIdentifier == infra.Identifier {
							for _, pipeline := range infraGroup.InstanceGroupedByPipelineExecutionList {
								fmt.Printf("   🔄 Pipeline: %s (%s)\n", pipeline.LastPipelineExecutionName, pipeline.LastPipelineExecutionId)
								fmt.Printf("   📊 Instances: %d\n", pipeline.Count)
								fmt.Printf("   🕒 Last Deployed: %d\n", pipeline.LastDeployedAt)
								serviceInstances += pipeline.Count
							}
						}
					}
				}
			}
			totalInstances += serviceInstances
			fmt.Println()
		}

		fmt.Printf("📊 Summary for Infrastructure '%s':\n", infra.Name)
		fmt.Printf("   • Active Services: %d\n", len(servicesInInfra))
		fmt.Printf("   • Total Instances: %d\n", totalInstances)
	}

	return nil
}

// displayEnvironments displays a list of environments
func displayEnvironments(environments []pkg.Environment, orgIdentifier, projectIdentifier string) {
	// Determine scope level
	var scope string
	if projectIdentifier != "" {
		scope = "project"
	} else if orgIdentifier != "" {
		scope = "organization"  
	} else {
		scope = "account"
	}

	fmt.Printf("Found %d environment(s) at %s level:\n\n", len(environments), scope)
	for i, env := range environments {
		fmt.Printf("%d. 🌍 %s (%s)\n", i+1, env.Name, env.Identifier)
		if env.Description != "" {
			fmt.Printf("   📝 Description: %s\n", env.Description)
		}
		fmt.Printf("   🏷️  Type: %s\n", env.Type)
		if len(env.Tags) > 0 {
			var tagStrings []string
			for k, v := range env.Tags {
				tagStrings = append(tagStrings, fmt.Sprintf("%s:%s", k, v))
			}
			fmt.Printf("   🏷️  Tags: %s\n", strings.Join(tagStrings, ", "))
		}
		fmt.Println()
	}
}

// displayInfrastructures displays a list of infrastructures
func displayInfrastructures(infrastructures []pkg.Infrastructure, environmentID string) {
	fmt.Printf("Found %d Kubernetes infrastructure(s) in environment '%s':\n\n", len(infrastructures), environmentID)
	for i, infra := range infrastructures {
		fmt.Printf("%d. 🏗️  %s (%s)\n", i+1, infra.Name, infra.Identifier)
		if infra.Description != "" {
			fmt.Printf("   📝 Description: %s\n", infra.Description)
		}
		if infra.DeploymentType != "" {
			fmt.Printf("   🚀 Deployment Type: %s\n", infra.DeploymentType)
		}
		if infra.Type != "" {
			fmt.Printf("   🏷️  Type: %s\n", infra.Type)
		}
		if len(infra.Tags) > 0 {
			var tagStrings []string
			for k, v := range infra.Tags {
				tagStrings = append(tagStrings, fmt.Sprintf("%s:%s", k, v))
			}
			fmt.Printf("   🏷️  Tags: %s\n", strings.Join(tagStrings, ", "))
		}
		fmt.Println()
	}
}

// displayServices displays a list of services
func displayServices(services []pkg.Service, orgIdentifier, projectIdentifier string) {
	// Determine scope level
	var scope string
	if projectIdentifier != "" {
		scope = "project"
	} else if orgIdentifier != "" {
		scope = "organization"
	} else {
		scope = "account"
	}

	fmt.Printf("Found %d service(s) at %s level:\n\n", len(services), scope)
	for i, service := range services {
		fmt.Printf("%d. 🚀 %s (%s)\n", i+1, service.Name, service.Identifier)
		if service.Description != "" {
			fmt.Printf("   📝 Description: %s\n", service.Description)
		}
		if len(service.Tags) > 0 {
			var tagStrings []string
			for k, v := range service.Tags {
				tagStrings = append(tagStrings, fmt.Sprintf("%s:%s", k, v))
			}
			fmt.Printf("   🏷️  Tags: %s\n", strings.Join(tagStrings, ", "))
		}
		fmt.Println()
	}
}
