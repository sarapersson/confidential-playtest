# ECS creates this role itself when a cluster is created, if the caller may
# create service-linked roles. The deploy role may not, so it is created here.
resource "aws_iam_service_linked_role" "ecs" {
  aws_service_name = "ecs.amazonaws.com"
}

# The role that ECS uses when it starts a task: pull the image and write logs.
data "aws_iam_policy_document" "execution_trust" {
  statement {
    actions = ["sts:AssumeRole"]

    principals {
      type        = "Service"
      identifiers = ["ecs-tasks.amazonaws.com"]
    }
  }
}

resource "aws_iam_role" "execution" {
  name               = "${local.service_name}-execution"
  assume_role_policy = data.aws_iam_policy_document.execution_trust.json
}

resource "aws_iam_role_policy_attachment" "execution" {
  role       = aws_iam_role.execution.name
  policy_arn = "arn:aws:iam::aws:policy/service-role/AmazonECSTaskExecutionRolePolicy"
}

# The role that ECS uses when Express Mode creates or changes the load
# balancer, the security groups, the certificate, the scaling and the alarm.
data "aws_iam_policy_document" "infrastructure_trust" {
  statement {
    actions = ["sts:AssumeRole"]

    principals {
      type        = "Service"
      identifiers = ["ecs.amazonaws.com"]
    }
  }
}

resource "aws_iam_role" "infrastructure" {
  name               = "${local.service_name}-infrastructure"
  assume_role_policy = data.aws_iam_policy_document.infrastructure_trust.json
}

resource "aws_iam_role_policy_attachment" "infrastructure" {
  role       = aws_iam_role.infrastructure.name
  policy_arn = "arn:aws:iam::aws:policy/service-role/AmazonECSInfrastructureRoleforExpressGatewayServices"
}

# Lets AWS verify the tokens that GitHub Actions issues to its jobs.
resource "aws_iam_openid_connect_provider" "github" {
  url            = "https://token.actions.githubusercontent.com"
  client_id_list = ["sts.amazonaws.com"]
}

# Only a job that runs in the "production" environment of this repository can
# assume the role. The numbers are the IDs of the owner and the repository,
# which GitHub puts in the token so that a reused name does not match.
data "aws_iam_policy_document" "deploy_trust" {
  statement {
    actions = ["sts:AssumeRoleWithWebIdentity"]

    principals {
      type        = "Federated"
      identifiers = [aws_iam_openid_connect_provider.github.arn]
    }

    condition {
      test     = "StringEquals"
      variable = "token.actions.githubusercontent.com:aud"
      values   = ["sts.amazonaws.com"]
    }

    condition {
      test     = "StringEquals"
      variable = "token.actions.githubusercontent.com:sub"
      values   = ["repo:sarapersson@30837182/confidential-playtest@1466689277:environment:production"]
    }
  }
}

resource "aws_iam_role" "deploy" {
  name               = "${local.service_name}-deploy"
  assume_role_policy = data.aws_iam_policy_document.deploy_trust.json
}

# What the deploy job may do: push to the one repository, and the actions that
# aws-actions/amazon-ecs-deploy-express-service lists in its README, limited to
# the one cluster and the one service. Task definitions and gateways are the
# exceptions, see below.
data "aws_iam_policy_document" "deploy" {
  # ECR issues the login token for the whole registry, so this action cannot
  # be limited to a repository.
  statement {
    sid       = "LogInToEcr"
    actions   = ["ecr:GetAuthorizationToken"]
    resources = ["*"]
  }

  statement {
    sid = "PushTheImage"
    actions = [
      "ecr:BatchCheckLayerAvailability",
      "ecr:BatchGetImage",
      "ecr:CompleteLayerUpload",
      "ecr:InitiateLayerUpload",
      "ecr:PutImage",
      "ecr:UploadLayerPart",
    ]
    resources = [aws_ecr_repository.service.arn]
  }

  statement {
    sid = "DeployTheService"
    actions = [
      "ecs:CreateCluster",
      "ecs:CreateExpressGatewayService",
      "ecs:DescribeClusters",
      "ecs:DescribeExpressGatewayService",
      "ecs:DescribeServiceDeployments",
      "ecs:DescribeServices",
      "ecs:ListServiceDeployments",
      "ecs:TagResource",
      "ecs:UntagResource",
      "ecs:UpdateExpressGatewayService",
    ]
    resources = [
      "${local.ecs_arn_prefix}:cluster/${local.cluster_name}",
      "${local.ecs_arn_prefix}:service/${local.cluster_name}/${local.service_name}",
      "${local.ecs_arn_prefix}:service-deployment/${local.cluster_name}/${local.service_name}/*",
    ]
  }

  # Express Mode chooses the name of the task definition, so it is not known
  # here.
  statement {
    sid = "RegisterTheTaskDefinition"
    actions = [
      "ecs:RegisterTaskDefinition",
      "ecs:TagResource",
      "ecs:UntagResource",
    ]
    resources = ["${local.ecs_arn_prefix}:task-definition/*"]
  }

  # The README of the action does not mention gateways. The AWS reference for
  # ECS lists these actions for the calls that create and update an Express
  # service. ECS chooses the name of the gateway, so it is not known here.
  statement {
    sid = "CreateTheGateway"
    actions = [
      "ecs:AssociateGatewayWithCluster",
      "ecs:CreateGateway",
      "ecs:TagResource",
    ]
    resources = ["${local.ecs_arn_prefix}:gateway/*"]
  }

  statement {
    sid       = "PassTheTwoRolesToEcs"
    actions   = ["iam:PassRole"]
    resources = [aws_iam_role.execution.arn, aws_iam_role.infrastructure.arn]

    condition {
      test     = "StringEquals"
      variable = "iam:PassedToService"
      values   = ["ecs.amazonaws.com", "ecs-tasks.amazonaws.com"]
    }
  }
}

resource "aws_iam_role_policy" "deploy" {
  name   = "deploy"
  role   = aws_iam_role.deploy.name
  policy = data.aws_iam_policy_document.deploy.json
}
