# Newman CI/CD Integration

This document describes the Newman CI/CD integration for the Task Manager API project, including GitHub Actions workflows and local testing scripts.

## Overview

Newman is a command-line collection runner for Postman. It allows you to run and test a Postman collection directly from the command line, making it perfect for CI/CD pipelines and automated testing.

## Files Structure

```
.github/workflows/
├── ci.yml                    # Main CI/CD pipeline
├── deploy.yml               # Deployment workflow
└── newman-standalone.yml    # Standalone Newman tests

postman/
├── Task_Manager_API.postman_collection.json
├── Task_Manager_Development.postman_environment.json
├── Task_Manager_Production.postman_environment.json
└── newman-test-environment.json

scripts/
└── run-newman.sh            # Local Newman runner script

docs/
└── NEWMAN_CI_CD.md          # This documentation
```

## GitHub Actions Workflows

### 1. CI Pipeline (`ci.yml`)

The main CI pipeline includes:

- **Unit Tests**: Go unit tests with database integration
- **Build**: Application compilation
- **API Tests (Newman)**: Postman collection tests
- **Docker Test**: Containerized testing
- **Security Scan**: Gosec and Trivy security scans

#### Key Features:

- Runs on push to `main`/`develop` branches
- Runs on pull requests
- Parallel job execution for faster feedback
- Comprehensive test coverage
- Security scanning integration

### 2. Deployment Pipeline (`deploy.yml`)

The deployment pipeline handles:

- **Docker Image Build**: Multi-platform builds
- **Staging Deployment**: ECS deployment with Newman validation
- **Production Deployment**: Tag-based releases
- **Rollback Capability**: Manual rollback option

#### Key Features:

- Manual workflow dispatch
- Environment-specific deployments
- Newman smoke tests in production
- Automatic rollback on failure

### 3. Standalone Newman Tests (`newman-standalone.yml`)

A dedicated workflow for running Newman tests independently:

- Manual trigger with environment selection
- Customizable collection selection
- Detailed HTML and JSON reports
- PR comment integration

## Local Testing

### Using the Newman Runner Script

```bash
# Basic usage
./scripts/run-newman.sh

# Specify environment
./scripts/run-newman.sh staging

# Specify environment and collection
./scripts/run-newman.sh production Task_Manager_API

# Show help
./scripts/run-newman.sh --help
```

### Manual Newman Execution

```bash
# Install Newman
npm install -g newman newman-reporter-html

# Run tests
newman run postman/Task_Manager_API.postman_collection.json \
  -e postman/newman-test-environment.json \
  --reporters cli,html,json \
  --reporter-html-export report.html \
  --reporter-json-export report.json
```

## Environment Configuration

### Test Environment Variables

The Newman test environment supports the following variables:

- `base_url`: API base URL
- `api_version`: API version (v1)
- `environment`: Environment name (test, staging, production)
- `task_id`: Dynamic task ID for testing
- `timeout`: Request timeout in milliseconds

### Environment-Specific URLs

| Environment | Default URL           | Description            |
| ----------- | --------------------- | ---------------------- |
| local       | http://localhost:8080 | Local development      |
| staging     | ${STAGING_URL}        | Staging environment    |
| production  | ${PRODUCTION_URL}     | Production environment |

## Required Secrets

For GitHub Actions to work properly, you need to configure the following secrets:

### Repository Secrets

```bash
# AWS Configuration
AWS_ACCESS_KEY_ID
AWS_SECRET_ACCESS_KEY
AWS_REGION

# Environment URLs
STAGING_URL
PRODUCTION_URL

# API Keys
PRODUCTION_API_KEY
```

### Environment Protection Rules

Configure environment protection rules in GitHub:

1. **Staging Environment**:

   - Require reviewers for deployments
   - Restrict to `main` branch

2. **Production Environment**:
   - Require reviewers for deployments
   - Restrict to release tags
   - Require staging deployment first

## Newman Report Formats

### CLI Reporter

- Real-time test execution feedback
- Pass/fail status for each test
- Summary statistics

### HTML Reporter

- Detailed test results with styling
- Request/response details
- Error messages and stack traces
- Suitable for sharing with stakeholders

### JSON Reporter

- Machine-readable format
- Suitable for CI/CD integration
- Can be parsed for automated decisions

## Best Practices

### 1. Test Organization

- Group related tests in folders
- Use descriptive test names
- Include both positive and negative test cases

### 2. Environment Management

- Use separate environments for different stages
- Keep sensitive data in GitHub Secrets
- Use environment variables for configuration

### 3. CI/CD Integration

- Run Newman tests after successful builds
- Use parallel execution for faster feedback
- Generate reports for each test run

### 4. Error Handling

- Use `--suppress-exit-code` for non-critical failures
- Implement proper cleanup in workflows
- Monitor test execution times

## Troubleshooting

### Common Issues

1. **Connection Refused**

   ```bash
   # Check if server is running
   curl http://localhost:8080/health
   ```

2. **Test Failures**

   ```bash
   # Run with verbose output
   newman run collection.json -e environment.json --verbose
   ```

3. **Environment Variables**
   ```bash
   # Check environment file
   cat postman/test-environment.json
   ```

### Debug Mode

Enable debug mode for detailed logging:

```bash
newman run collection.json -e environment.json --verbose --reporter cli
```

## Monitoring and Alerting

### GitHub Actions Notifications

- Configure notifications for workflow failures
- Set up branch protection rules
- Monitor deployment status

### Test Metrics

- Track test execution time
- Monitor pass/fail rates
- Set up alerts for test failures

## Future Enhancements

1. **Performance Testing**

   - Integrate Newman with k6 for load testing
   - Add response time assertions

2. **Test Data Management**

   - Automated test data setup/cleanup
   - Database seeding for tests

3. **Advanced Reporting**

   - Integration with test management tools
   - Trend analysis and dashboards

4. **Multi-Environment Testing**
   - Parallel testing across environments
   - Environment comparison reports

## Resources

- [Newman Documentation](https://learning.postman.com/docs/running-collections/using-newman-cli/command-line-integration-with-newman/)
- [GitHub Actions Documentation](https://docs.github.com/en/actions)
- [Postman Testing](https://learning.postman.com/docs/writing-scripts/test-scripts/)
