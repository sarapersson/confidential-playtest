locals {
  # The deploy job in .github/workflows/ci.yml uses the same service name, and
  # the cluster that the deploy action uses when none is given.
  cluster_name = "default"
  service_name = "confidential-playtest"

  ecs_arn_prefix = "arn:aws:ecs:${data.aws_region.current.region}:${data.aws_caller_identity.current.account_id}"
}
