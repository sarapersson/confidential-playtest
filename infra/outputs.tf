output "deploy_role_arn" {
  type        = string
  description = "ARN of the role that the deploy job assumes."
  value       = aws_iam_role.deploy.arn
}

output "ecr_repository_url" {
  type        = string
  description = "URL of the repository that the deploy job pushes the image to."
  value       = aws_ecr_repository.service.repository_url
}

output "execution_role_arn" {
  type        = string
  description = "ARN of the role that ECS uses when it starts a task."
  value       = aws_iam_role.execution.arn
}

output "infrastructure_role_arn" {
  type        = string
  description = "ARN of the role that ECS uses to manage what Express Mode creates."
  value       = aws_iam_role.infrastructure.arn
}

output "log_group_name" {
  type        = string
  description = "Name of the log group that the service writes to."
  value       = aws_cloudwatch_log_group.service.name
}
