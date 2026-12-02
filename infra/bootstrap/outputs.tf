output "state_bucket" {
  type        = string
  description = "Name of the bucket that holds the Terraform state."
  value       = aws_s3_bucket.state.bucket
}
