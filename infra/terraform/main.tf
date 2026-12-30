terraform {
  required_version = ">= 1.10"
  required_providers {
    aws    = { source = "hashicorp/aws", version = "~> 6.0" }
    random = { source = "hashicorp/random", version = "~> 3.6" }
  }
}
variable "gateway_zip" { type = string }
variable "apps_with_data" {
  type    = set(string)
  default = []
  validation {
    condition     = alltrue([for s in var.apps_with_data : can(regex("^[a-z][a-z0-9-]{0,39}$", s))])
    error_message = "Use DNS labels for app names."
  }
}
data "aws_caller_identity" "current" {}
data "aws_region" "current" {}
locals {
  region        = data.aws_region.current.region
  account       = data.aws_caller_identity.current.account_id
  lambda_prefix = "arn:aws:lambda:${local.region}:${local.account}:function:perchkit-app-"
  lambda_trust  = jsonencode({ Version = "2012-10-17", Statement = [{ Effect = "Allow", Principal = { Service = "lambda.amazonaws.com" }, Action = "sts:AssumeRole" }] })
}
resource "aws_s3_bucket" "files" {
  bucket_prefix = "perchkit-"
}
resource "aws_s3_bucket_public_access_block" "files" {
  bucket                  = aws_s3_bucket.files.id
  block_public_acls       = true
  ignore_public_acls      = true
  block_public_policy     = true
  restrict_public_buckets = true
}
resource "aws_dynamodb_table" "db" {
  name         = "perchkit"
  billing_mode = "PAY_PER_REQUEST"
  hash_key     = "pk"
  range_key    = "sk"
  attribute {
    name = "pk"
    type = "S"
  }
  attribute {
    name = "sk"
    type = "S"
  }
  ttl {
    attribute_name = "ttl"
    enabled        = true
  }
}
resource "aws_iam_role" "app" {
  for_each           = setunion(var.apps_with_data, toset(["_default"]))
  name               = each.key == "_default" ? "perchkit-log-only" : "perchkit-data-${each.key}"
  assume_role_policy = local.lambda_trust
}
resource "aws_iam_role_policy" "app" {
  for_each = aws_iam_role.app
  role     = each.value.id
  policy = jsonencode({
    Version = "2012-10-17"
    Statement = concat([{
      Effect   = "Allow"
      Action   = ["logs:CreateLogGroup", "logs:CreateLogStream", "logs:PutLogEvents"]
      Resource = "arn:aws:logs:${local.region}:${local.account}:log-group:/aws/lambda/perchkit-app-${each.key == "_default" ? "*" : each.key}:*"
      }], each.key == "_default" ? [] : [{
      Effect    = "Allow"
      Action    = ["dynamodb:GetItem", "dynamodb:PutItem", "dynamodb:UpdateItem", "dynamodb:Query", "dynamodb:DeleteItem"]
      Resource  = aws_dynamodb_table.db.arn
      Condition = { "ForAllValues:StringEquals" = { "dynamodb:LeadingKeys" = ["APPDATA#${each.key}", "SHARES#${each.key}"] }, Null = { "dynamodb:LeadingKeys" = "false" } }
    }])
  })
}
resource "aws_iam_role" "gateway" {
  name               = "perchkit-gateway"
  assume_role_policy = local.lambda_trust
}
resource "aws_cloudwatch_log_group" "gateway" {
  name              = "/aws/lambda/perchkit-gateway"
  retention_in_days = 14
}
resource "aws_iam_role_policy" "gateway" {
  role = aws_iam_role.gateway.id
  policy = jsonencode({ Version = "2012-10-17", Statement = [
    { Effect = "Allow", Action = ["logs:CreateLogStream", "logs:PutLogEvents"], Resource = "${aws_cloudwatch_log_group.gateway.arn}:*" },
    { Effect = "Allow", Action = "s3:GetObject", Resource = "${aws_s3_bucket.files.arn}/releases/*" },
    { Effect = "Allow", Action = "lambda:InvokeFunction", Resource = "${local.lambda_prefix}*" },
    { Effect = "Allow", Action = "dynamodb:GetItem", Resource = aws_dynamodb_table.db.arn, Condition = { "ForAllValues:StringLike" = { "dynamodb:LeadingKeys" = ["APPS", "SHARES#*", "SESSIONS#*"] } } },
    { Effect = "Allow", Action = ["dynamodb:PutItem", "dynamodb:UpdateItem", "dynamodb:ConditionCheckItem"], Resource = aws_dynamodb_table.db.arn, Condition = { "ForAllValues:StringLike" = { "dynamodb:LeadingKeys" = ["APP#*", "SHARES#*", "SESSIONS#*"] } } }
  ] })
}
resource "random_password" "origin" {
  length  = 48
  special = false
}
resource "aws_lambda_function" "gateway" {
  function_name    = "perchkit-gateway"
  role             = aws_iam_role.gateway.arn
  handler          = "bootstrap"
  runtime          = "provided.al2023"
  architectures    = ["arm64"]
  filename         = var.gateway_zip
  source_code_hash = filebase64sha256(var.gateway_zip)
  memory_size      = 256
  timeout          = 28
  environment {
    variables = {
      TABLE_NAME    = aws_dynamodb_table.db.name
      BUCKET_NAME   = aws_s3_bucket.files.id
      ORIGIN_SECRET = random_password.origin.result
    }
  }
  depends_on = [aws_iam_role_policy.gateway]
}
resource "aws_apigatewayv2_api" "gateway" {
  name          = "perchkit"
  protocol_type = "HTTP"
}
resource "aws_apigatewayv2_integration" "gateway" {
  api_id                 = aws_apigatewayv2_api.gateway.id
  integration_type       = "AWS_PROXY"
  integration_uri        = aws_lambda_function.gateway.invoke_arn
  payload_format_version = "2.0"
}
resource "aws_apigatewayv2_route" "gateway" {
  api_id    = aws_apigatewayv2_api.gateway.id
  route_key = "$default"
  target    = "integrations/${aws_apigatewayv2_integration.gateway.id}"
}
resource "aws_apigatewayv2_stage" "gateway" {
  api_id      = aws_apigatewayv2_api.gateway.id
  name        = "$default"
  auto_deploy = true
  default_route_settings {
    throttling_burst_limit = 30
    throttling_rate_limit  = 15
  }
}
resource "aws_lambda_permission" "http" {
  statement_id  = "PerchkitHTTP"
  action        = "lambda:InvokeFunction"
  function_name = aws_lambda_function.gateway.function_name
  principal     = "apigateway.amazonaws.com"
  source_arn    = "${aws_apigatewayv2_api.gateway.execution_arn}/*/*"
}
