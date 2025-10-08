# Harness CLI - Hierarchical Resource Navigator

A CLI tool for navigating and managing Harness resources hierarchically. This tool allows you to explore your Harness environments, infrastructures, and services in an organized, interactive manner.

## Features

- **Hierarchical Navigation**: Navigate through environments → infrastructures → services
- **Multi-Scope Support**: Works at account, organization, and project levels
- **Interactive Selection**: User-friendly prompts for resource selection
- **Kubernetes Focus**: Filters and prioritizes Kubernetes infrastructures
- **Rich Display**: Formatted output with emojis and clear organization

## Installation

```bash
go build -o protect .
```

## Usage

### Interactive Navigation

Navigate through your Harness resources interactively:

```bash
# Account level navigation
./protect navigate --account-id YOUR_ACCOUNT_ID --token YOUR_TOKEN

# Organization level navigation  
./protect navigate --account-id YOUR_ACCOUNT_ID --org YOUR_ORG --token YOUR_TOKEN

# Project level navigation
./protect navigate --account-id YOUR_ACCOUNT_ID --org YOUR_ORG --project YOUR_PROJECT --token YOUR_TOKEN
```

### List Commands

#### List Environments

```bash
# List environments at account level
./protect list-envs --account-id YOUR_ACCOUNT_ID --token YOUR_TOKEN

# List environments at organization level
./protect list-envs --account-id YOUR_ACCOUNT_ID --org YOUR_ORG --token YOUR_TOKEN

# List environments at project level
./protect list-envs --account-id YOUR_ACCOUNT_ID --org YOUR_ORG --project YOUR_PROJECT --token YOUR_TOKEN
```

#### List Infrastructures

```bash
# List infrastructures for a specific environment
./protect list-infras ENVIRONMENT_ID --account-id YOUR_ACCOUNT_ID --token YOUR_TOKEN
```

#### List Services

```bash
# List services at account level
./protect list-services --account-id YOUR_ACCOUNT_ID --token YOUR_TOKEN

# List services at organization level
./protect list-services --account-id YOUR_ACCOUNT_ID --org YOUR_ORG --token YOUR_TOKEN

# List services at project level
./protect list-services --account-id YOUR_ACCOUNT_ID --org YOUR_ORG --project YOUR_PROJECT --token YOUR_TOKEN
```

## Scope Levels

The CLI supports three scope levels:

1. **Account Level**: Provide only `--account-id`
   - Shows resources across the entire account
   
2. **Organization Level**: Provide `--account-id` and `--org`
   - Shows resources within a specific organization
   
3. **Project Level**: Provide `--account-id`, `--org`, and `--project`
   - Shows resources within a specific project

## Authentication

You can provide your Harness Personal Access Token (PAT) in two ways:

1. **Via Flag**: Use the `--token` flag
2. **Interactive Prompt**: If no token is provided, you'll be prompted to enter it securely

## Navigation Flow

The interactive navigation follows this flow:

1. **Select Environment**: Choose from available environments at your specified scope
2. **Select Infrastructure**: Choose from Kubernetes infrastructures in the selected environment
3. **View Services**: See active services running on the selected infrastructure
4. **Continue or Exit**: Choose to navigate to another environment or exit

## Examples

### Basic Account-Level Navigation

```bash
./protect navigate --account-id abc123 --token your_token_here
```

This will:
1. Show all environments at the account level
2. Let you select an environment
3. Show Kubernetes infrastructures in that environment
4. Let you select an infrastructure
5. Display active services on that infrastructure

### Organization-Level Service Listing

```bash
./protect list-services --account-id abc123 --org myorg --token your_token_here
```

This will list all services within the "myorg" organization.

### Project-Level Environment Listing

```bash
./protect list-envs --account-id abc123 --org myorg --project myproject --token your_token_here
```

This will list all environments within the "myproject" project.

## Output Features

- 🌍 **Environments**: Displayed with names, identifiers, types, and tags
- 🏗️ **Infrastructures**: Shows Kubernetes infrastructures with deployment types
- 🚀 **Services**: Lists active services with instance counts and deployment information
- 📊 **Summaries**: Provides counts and statistics for easy overview

## Requirements

- Go 1.19 or later
- Valid Harness account and Personal Access Token (PAT)
- Sufficient permissions to access environments, infrastructures, and services

## Error Handling

The CLI includes comprehensive error handling for:
- Invalid credentials
- Network connectivity issues
- Missing resources
- Insufficient permissions
- API rate limits

## Legacy Features

The tool also maintains backward compatibility with the original functionality:

```bash
# Original environment listing (legacy)
./protect --account-id YOUR_ACCOUNT_ID --token YOUR_TOKEN

# With additional test flags
./protect --account-id YOUR_ACCOUNT_ID --org YOUR_ORG --project YOUR_PROJECT --show-all-resources --token YOUR_TOKEN
```
