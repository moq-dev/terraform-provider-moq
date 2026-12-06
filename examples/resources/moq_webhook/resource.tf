# Signed JSON deliveries: verify each with secret.
resource "moq_webhook" "recordings" {
  project_id = moq_project.example.id
  url        = "https://hooks.example.com/moq"
  events     = ["recording.ready", "recording.failed"]
  prefix     = "live"
}

output "webhook_secret" {
  value     = moq_webhook.recordings.secret
  sensitive = true
}

# A readable message in a Slack channel.
resource "moq_webhook" "slack" {
  project_id = moq_project.example.id
  url        = var.slack_webhook_url
  format     = "slack"
  events     = ["broadcast.started", "integration.webhook"]
}
