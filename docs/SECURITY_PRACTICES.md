# Security Practices and Credential Management

## Overview

This document outlines the security practices and credential management guidelines for the Task Manager application. All team members must follow these practices to ensure the security of our application and infrastructure.

## Table of Contents

1. [DevSecOps Pipeline](#devsecops-pipeline)
2. [Credential Management](#credential-management)
3. [Security Headers](#security-headers)
4. [Secrets Management](#secrets-management)
5. [Dependency Management](#dependency-management)
6. [Code Security Best Practices](#code-security-best-practices)
7. [Incident Response](#incident-response)

---

## DevSecOps Pipeline

Our CI/CD pipeline includes multiple security scanning tools that run automatically on every push and pull request:

### 1. SAST (Static Application Security Testing)

**Tool**: Gosec

- **Purpose**: Scans Go source code for security vulnerabilities
- **Runs**: On every push and PR
- **Security Gate**: Fails build on HIGH/CRITICAL severity issues
- **Reports**: Available in GitHub Actions artifacts

**Common Issues Detected**:
- SQL injection vulnerabilities
- Command injection risks
- Weak cryptographic practices
- Insecure random number generation
- Path traversal vulnerabilities

### 2. Dependency Vulnerability Scanning

**Tool**: Trivy

- **Purpose**: Scans dependencies for known vulnerabilities (CVEs)
- **Runs**: On every push and PR
- **Security Gate**: Fails build on HIGH/CRITICAL vulnerabilities
- **Reports**: Uploaded to GitHub Security tab (SARIF format)

**Actions Required**:
- Update vulnerable dependencies promptly
- Review security advisories regularly
- Use `go mod tidy` to keep dependencies clean

### 3. Secrets Scanning

**Tool**: TruffleHog

- **Purpose**: Detects accidentally committed secrets and credentials
- **Runs**: On every push and PR
- **Security Gate**: Fails build if secrets are detected
- **Scans**: API keys, passwords, tokens, private keys, etc.

**What It Detects**:
- AWS credentials
- GitHub tokens
- Database passwords
- API keys
- Private SSH keys
- JWT secrets

---

## Credential Management

### Environment Variables

**NEVER** commit credentials to the repository. Always use environment variables:

```bash
# ❌ BAD - Hardcoded credentials
DATABASE_URL="postgres://user:password123@localhost:5432/db"

# ✅ GOOD - Use environment variables
DATABASE_URL="${DB_USER}:${DB_PASSWORD}@${DB_HOST}:${DB_PORT}/${DB_NAME}"
```

### Configuration Files

1. **Use `.env` files for local development**:
   ```bash
   # .env (NEVER commit this file)
   DATABASE_URL=postgres://user:password@localhost:5432/taskdb
   JWT_SECRET=your-secret-key
   API_KEY=your-api-key
   ```

2. **Provide `.env.example` template**:
   ```bash
   # .env.example (Safe to commit)
   DATABASE_URL=postgres://user:password@localhost:5432/taskdb
   JWT_SECRET=change-me-in-production
   API_KEY=your-api-key-here
   ```

3. **Ensure `.env` is in `.gitignore`**:
   ```gitignore
   # Environment files
   .env
   .env.local
   .env.*.local
   *.key
   *.pem
   ```

### Production Secrets

For production environments, use secure secret management:

#### Option 1: GitHub Secrets (for CI/CD)

```yaml
# .github/workflows/deploy.yml
env:
  DATABASE_URL: ${{ secrets.DATABASE_URL }}
  API_KEY: ${{ secrets.API_KEY }}
```

#### Option 2: Cloud Provider Secret Managers

- **AWS**: AWS Secrets Manager or AWS Systems Manager Parameter Store
- **GCP**: Google Secret Manager
- **Azure**: Azure Key Vault

Example using AWS Secrets Manager:

```go
import (
    "github.com/aws/aws-sdk-go/aws/session"
    "github.com/aws/aws-sdk-go/service/secretsmanager"
)

func getSecret(secretName string) (string, error) {
    sess := session.Must(session.NewSession())
    svc := secretsmanager.New(sess)
    
    input := &secretsmanager.GetSecretValueInput{
        SecretId: aws.String(secretName),
    }
    
    result, err := svc.GetSecretValue(input)
    if err != nil {
        return "", err
    }
    
    return *result.SecretString, nil
}
```

#### Option 3: Docker Secrets (for Docker Swarm)

```yaml
# docker-compose.yml
services:
  app:
    secrets:
      - db_password
      - api_key

secrets:
  db_password:
    external: true
  api_key:
    external: true
```

### SSH Keys and Certificates

1. **Never commit private keys**
2. **Use SSH agent forwarding** for deployment
3. **Rotate keys regularly** (every 90 days)
4. **Use separate keys** for different environments

```bash
# Generate SSH key for production
ssh-keygen -t ed25519 -C "production-deploy" -f ~/.ssh/production_key

# Add to SSH agent
ssh-add ~/.ssh/production_key

# Use in deployment
ssh -i ~/.ssh/production_key user@production-server
```

---

## Security Headers

Our application implements comprehensive security headers via the `SecurityHeadersMiddleware`:

### Implemented Headers

1. **X-Content-Type-Options: nosniff**
   - Prevents MIME type sniffing
   - Protects against drive-by download attacks

2. **X-XSS-Protection: 1; mode=block**
   - Enables browser XSS filter
   - Blocks page if XSS attack detected

3. **X-Frame-Options: DENY**
   - Prevents clickjacking attacks
   - Disallows embedding in frames/iframes

4. **Strict-Transport-Security: max-age=31536000; includeSubDomains**
   - Enforces HTTPS connections
   - Valid for 1 year (31536000 seconds)
   - Applies to all subdomains

5. **Content-Security-Policy: default-src 'self'; script-src 'self'; object-src 'none'**
   - Restricts resource loading
   - Prevents XSS and data injection attacks
   - Only allows resources from same origin

6. **Referrer-Policy: strict-origin-when-cross-origin**
   - Controls referrer information
   - Protects user privacy

7. **Permissions-Policy: geolocation=(), microphone=(), camera=()**
   - Disables unnecessary browser features
   - Reduces attack surface

### Testing Security Headers

```bash
# Test with curl
curl -I https://your-api.com/health

# Or use online tools
# - https://securityheaders.com
# - https://observatory.mozilla.org
```

---

## Secrets Management

### Best Practices

1. **Rotate Secrets Regularly**
   - Database passwords: Every 90 days
   - API keys: Every 180 days
   - JWT secrets: Every year or on breach

2. **Use Strong Secrets**
   ```bash
   # Generate strong random secrets
   openssl rand -base64 32
   
   # Or use Go
   go run -c 'import "crypto/rand"; import "encoding/base64"; b := make([]byte, 32); rand.Read(b); println(base64.StdEncoding.EncodeToString(b))'
   ```

3. **Principle of Least Privilege**
   - Grant minimum necessary permissions
   - Use separate credentials for different services
   - Implement role-based access control (RBAC)

4. **Audit Access**
   - Log all secret access
   - Monitor for unusual patterns
   - Set up alerts for unauthorized access

### Secret Rotation Process

1. **Generate new secret**
2. **Update secret in secret manager**
3. **Deploy new version with dual support** (old + new)
4. **Verify all services use new secret**
5. **Remove old secret**
6. **Update documentation**

---

## Dependency Management

### Keeping Dependencies Secure

1. **Regular Updates**
   ```bash
   # Update dependencies
   go get -u ./...
   go mod tidy
   
   # Check for vulnerabilities
   go list -json -m all | docker run --rm -i sonatypecommunity/nancy:latest sleuth
   ```

2. **Review Dependency Changes**
   - Check release notes
   - Review security advisories
   - Test thoroughly before deploying

3. **Use Dependency Pinning**
   ```go
   // go.mod
   require (
       github.com/gin-gonic/gin v1.9.1  // Pin to specific version
       github.com/lib/pq v1.10.9
   )
   ```

4. **Monitor Security Advisories**
   - Enable GitHub Dependabot alerts
   - Subscribe to Go security mailing list
   - Review Trivy scan results

### Handling Vulnerabilities

When Trivy detects vulnerabilities:

1. **Assess Severity**
   - CRITICAL: Fix immediately
   - HIGH: Fix within 7 days
   - MEDIUM: Fix within 30 days
   - LOW: Fix in next release cycle

2. **Update Dependency**
   ```bash
   # Update specific package
   go get -u github.com/vulnerable/package@v1.2.3
   go mod tidy
   ```

3. **Test Changes**
   ```bash
   # Run tests
   make test
   
   # Run integration tests
   make test-integration
   ```

4. **Document Changes**
   - Update CHANGELOG.md
   - Note security fix in commit message
   - Reference CVE number

---

## Code Security Best Practices

### Input Validation

```go
// ✅ GOOD - Validate and sanitize input
func CreateTask(c *gin.Context) {
    var req CreateTaskRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(400, gin.H{"error": "invalid input"})
        return
    }
    
    // Validate title length
    if len(req.Title) > 200 {
        c.JSON(400, gin.H{"error": "title too long"})
        return
    }
    
    // Sanitize input
    req.Title = html.EscapeString(req.Title)
}
```

### SQL Injection Prevention

```go
// ❌ BAD - SQL injection vulnerability
query := fmt.Sprintf("SELECT * FROM tasks WHERE id = %s", id)
db.Query(query)

// ✅ GOOD - Use parameterized queries
query := "SELECT * FROM tasks WHERE id = $1"
db.Query(query, id)
```

### Authentication & Authorization

```go
// ✅ GOOD - Verify authentication
func AuthMiddleware() gin.HandlerFunc {
    return func(c *gin.Context) {
        token := c.GetHeader("Authorization")
        
        if token == "" {
            c.AbortWithStatusJSON(401, gin.H{"error": "unauthorized"})
            return
        }
        
        // Verify token
        claims, err := verifyJWT(token)
        if err != nil {
            c.AbortWithStatusJSON(401, gin.H{"error": "invalid token"})
            return
        }
        
        c.Set("user_id", claims.UserID)
        c.Next()
    }
}
```

### Error Handling

```go
// ❌ BAD - Exposes internal details
if err != nil {
    c.JSON(500, gin.H{"error": err.Error()})
}

// ✅ GOOD - Generic error message
if err != nil {
    log.Error("Database error", err)
    c.JSON(500, gin.H{"error": "internal server error"})
}
```

### Cryptography

```go
// ❌ BAD - Weak hashing
import "crypto/md5"
hash := md5.Sum([]byte(password))

// ✅ GOOD - Use bcrypt for passwords
import "golang.org/x/crypto/bcrypt"
hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
```

---

## Incident Response

### If Secrets Are Exposed

1. **Immediate Actions**:
   - Revoke compromised credentials immediately
   - Generate new credentials
   - Update all services with new credentials
   - Notify security team

2. **Investigation**:
   - Identify scope of exposure
   - Check access logs for unauthorized use
   - Determine timeline of exposure

3. **Remediation**:
   - Remove secrets from Git history:
     ```bash
     # Use BFG Repo-Cleaner
     bfg --replace-text passwords.txt
     git reflog expire --expire=now --all
     git gc --prune=now --aggressive
     ```
   - Force push cleaned repository
   - Notify all team members to re-clone

4. **Prevention**:
   - Add secret to `.gitignore`
   - Update pre-commit hooks
   - Conduct security training

### Security Incident Contacts

- **Security Team**: security@yourcompany.com
- **On-Call Engineer**: +1-XXX-XXX-XXXX
- **Incident Response**: https://your-incident-response-system.com

---

## Security Checklist

### Before Committing Code

- [ ] No hardcoded credentials
- [ ] All secrets in environment variables
- [ ] Input validation implemented
- [ ] Parameterized queries used
- [ ] Error messages don't expose internals
- [ ] Security headers configured
- [ ] Authentication/authorization checked
- [ ] Gosec scan passes locally

### Before Deploying

- [ ] All security scans pass (Gosec, Trivy, TruffleHog)
- [ ] Dependencies up to date
- [ ] No HIGH/CRITICAL vulnerabilities
- [ ] Environment variables configured
- [ ] SSL/TLS certificates valid
- [ ] Monitoring and alerting configured
- [ ] Incident response plan reviewed

### Regular Maintenance

- [ ] Review security advisories (weekly)
- [ ] Update dependencies (monthly)
- [ ] Rotate secrets (quarterly)
- [ ] Security audit (annually)
- [ ] Penetration testing (annually)

---

## Additional Resources

- [OWASP Top 10](https://owasp.org/www-project-top-ten/)
- [Go Security Best Practices](https://github.com/OWASP/Go-SCP)
- [Gosec Rules](https://github.com/securego/gosec#available-rules)
- [CWE Top 25](https://cwe.mitre.org/top25/)
- [NIST Cybersecurity Framework](https://www.nist.gov/cyberframework)

---

## Questions?

If you have questions about security practices or need help with credential management, please contact the security team or create an issue in the repository.

**Remember**: Security is everyone's responsibility! 🔒
