# Email Alerts Setup Guide

## Overview

Alertmanager can send email notifications when alerts fire. This guide shows you how to configure it.

## Step 1: Choose Your Email Provider

### Option A: Gmail (Easiest)

1. **Enable 2-Factor Authentication** on your Gmail account
2. **Generate an App Password:**
   - Go to: https://myaccount.google.com/apppasswords
   - Select "Mail" and "Other (Custom name)"
   - Enter "Alertmanager" as the name
   - Copy the 16-character password (you'll use this in config)

### Option B: Other SMTP Providers

Common SMTP settings:

- **Gmail**: `smtp.gmail.com:587`
- **Outlook/Hotmail**: `smtp-mail.outlook.com:587`
- **Yahoo**: `smtp.mail.yahoo.com:587`
- **Custom SMTP**: Check your provider's documentation

## Step 2: Configure Alertmanager

Edit `docker/prometheus/alertmanager.yml`:

```yaml
global:
  smtp_smarthost: "smtp.gmail.com:587" # Your SMTP server
  smtp_from: "your-email@gmail.com" # Your email address
  smtp_auth_username: "your-email@gmail.com"
  smtp_auth_password: "your-app-password" # Gmail App Password or your password
  smtp_require_tls: true
```

**Replace these values:**

- `smtp_from`: Your email address
- `smtp_auth_username`: Your email address (same as above)
- `smtp_auth_password`:
  - For Gmail: Use the App Password you generated
  - For others: Your email password

## Step 3: Set Recipient Email

In the `receivers` section, update the `to` field:

```yaml
receivers:
  - name: "critical-email"
    email_configs:
      - to: "your-email@gmail.com" # CHANGE THIS
```

Replace `your-email@gmail.com` with the email address where you want to receive alerts.

## Step 4: Restart Alertmanager

```bash
docker-compose restart alertmanager
```

## Step 5: Test Email Alerts

### Quick Test Script

```bash
# Test by triggering a ServiceDown alert
./scripts/test-service-down.sh
```

This will:

1. Stop your app
2. Wait for alert to fire
3. Send you an email
4. Restart the app
5. Send you a resolution email

### Manual Test

```bash
# Stop the app
docker-compose stop app

# Wait 2+ minutes for alert to fire
sleep 130

# Check if email was sent (check your inbox)
# Then restart
docker-compose start app
```

## Email Content

You'll receive emails with:

- **Subject**: Alert name and severity
- **Body**:
  - Alert description
  - Service name
  - Severity level
  - Start time
  - Resolution time (when alert clears)

### Example Email Subjects:

- `🚨 CRITICAL: Task Manager Alert - ServiceDown`
- `⚠️ WARNING: Task Manager Alert - HighP99Latency`

## Troubleshooting

### Emails Not Sending

1. **Check Alertmanager logs:**

   ```bash
   docker-compose logs alertmanager | grep -i email
   ```

2. **Verify SMTP settings:**

   - Make sure port is correct (587 for TLS, 465 for SSL)
   - Check username/password are correct
   - For Gmail, make sure you're using App Password, not regular password

3. **Test SMTP connection:**

   ```bash
   docker-compose exec alertmanager wget -O- --post-data='test' http://localhost:9093/api/v2/alerts
   ```

4. **Check if alerts are firing:**
   ```bash
   ./scripts/check-alerts.sh
   ```

### Gmail App Password Issues

- Make sure 2FA is enabled
- Generate a new App Password if the old one doesn't work
- Don't use your regular Gmail password

### Other Email Providers

For non-Gmail providers, you may need to adjust:

- `smtp_smarthost`: Your provider's SMTP server
- `smtp_require_tls`: Set to `false` if your provider doesn't support TLS
- Port: May need to use 465 (SSL) instead of 587 (TLS)

## Security Note

⚠️ **Important**: The email password is stored in plain text in the config file.

**For production:**

- Use environment variables
- Use secrets management (Docker secrets, Kubernetes secrets, etc.)
- Restrict file permissions: `chmod 600 docker/prometheus/alertmanager.yml`

## Multiple Recipients

To send to multiple emails, add more entries:

```yaml
email_configs:
  - to: "admin@example.com"
  - to: "oncall@example.com"
  - to: "team@example.com"
```

## Different Emails for Different Alerts

You can create separate receivers:

```yaml
receivers:
  - name: "critical-email"
    email_configs:
      - to: "critical-alerts@example.com"

  - name: "warning-email"
    email_configs:
      - to: "warnings@example.com"
```

## Advanced: HTML Email Templates

The current config includes HTML formatting. You can customize the email template in the `html` field of each receiver.

## Testing Checklist

- [ ] Updated email address in config
- [ ] Updated SMTP settings
- [ ] Generated Gmail App Password (if using Gmail)
- [ ] Restarted Alertmanager
- [ ] Triggered a test alert
- [ ] Received email notification
- [ ] Received resolution email when alert cleared

## Quick Reference

**Config file**: `docker/prometheus/alertmanager.yml`

**Restart**: `docker-compose restart alertmanager`

**Check logs**: `docker-compose logs alertmanager`

**Test alerts**: `./scripts/test-service-down.sh`
