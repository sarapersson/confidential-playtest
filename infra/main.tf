data "aws_caller_identity" "current" {}

data "aws_region" "current" {}

# A tag is the git commit of the image and cannot be moved to another image.
# force_delete lets "terraform destroy" remove the repository with its images.
# The repository is set to scan each image when it is pushed, in addition to
# the scan in the pipeline.
resource "aws_ecr_repository" "service" {
  name                 = local.service_name
  image_tag_mutability = "IMMUTABLE"
  force_delete         = true

  image_scanning_configuration {
    scan_on_push = true
  }
}

# The service writes its logs here. Express Mode would otherwise create a log
# group of its own that keeps the logs forever.
resource "aws_cloudwatch_log_group" "service" {
  name              = "/ecs/${local.service_name}"
  retention_in_days = 30
}
