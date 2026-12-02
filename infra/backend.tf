# The state is kept in the bucket that the configuration in bootstrap/ creates.
# The name of the bucket is passed to "terraform init" with -backend-config, so
# that this file is the same for every account.
terraform {
  backend "s3" {
    key          = "confidential-playtest/terraform.tfstate"
    region       = "eu-north-1"
    encrypt      = true
    use_lockfile = true
  }
}
