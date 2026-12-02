# This configuration only creates the bucket that holds the Terraform state of
# the configuration in the parent directory. It has no backend block, because
# the bucket does not exist before this configuration has run. Its own state is
# a local file, which Git ignores. That file describes one bucket.
terraform {
  required_version = "~> 1.17.0"

  required_providers {
    aws = {
      source  = "hashicorp/aws"
      version = "6.74.0"
    }
  }
}
