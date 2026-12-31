output "profile" {
  value = {
    region         = local.region
    bucket         = aws_s3_bucket.files.id
    table          = aws_dynamodb_table.db.name
    distributionId = aws_cloudfront_distribution.apps.id
    url            = "https://${aws_cloudfront_distribution.apps.domain_name}"
    appRoleArn     = aws_iam_role.app["_default"].arn
    appRoles       = { for k in var.apps_with_data : k => aws_iam_role.app[k].arn }
    navigationLogs = try(aws_cloudwatch_log_group.navigation[0].name, "")
    defaultAccess  = "public"
  }
}
output "operator_policy" {
  value = jsonencode({ Version = "2012-10-17", Statement = [
    { Effect = "Allow", Action = ["s3:ListBucket", "s3:GetBucketLocation"], Resource = aws_s3_bucket.files.arn },
    { Effect = "Allow", Action = ["s3:PutObject", "s3:DeleteObject", "s3:GetObject"], Resource = [for p in ["public", "releases"] : "${aws_s3_bucket.files.arn}/${p}/*"] },
    { Effect = "Allow", Action = ["dynamodb:GetItem", "dynamodb:Query", "dynamodb:PutItem", "dynamodb:UpdateItem", "dynamodb:DeleteItem", "dynamodb:DescribeTable", "dynamodb:ConditionCheckItem"], Resource = aws_dynamodb_table.db.arn },
    { Effect = "Allow", Action = ["lambda:CreateFunction", "lambda:GetFunction", "lambda:GetFunctionConfiguration", "lambda:UpdateFunctionCode", "lambda:UpdateFunctionConfiguration", "lambda:PublishVersion", "lambda:InvokeFunction", "lambda:DeleteFunction", "lambda:ListVersionsByFunction"], Resource = "${local.lambda_prefix}*" },
    { Effect = "Allow", Action = "iam:PassRole", Resource = [for role in aws_iam_role.app : role.arn], Condition = { StringEquals = { "iam:PassedToService" = "lambda.amazonaws.com" } } },
    { Effect = "Allow", Action = "cloudfront:CreateInvalidation", Resource = aws_cloudfront_distribution.apps.arn },
    { Effect = "Allow", Action = "logs:FilterLogEvents", Resource = "arn:aws:logs:us-east-1:${local.account}:log-group:/aws/cloudfront/function/perchkit-navigation:*" },
    { Effect = "Allow", Action = ["logs:FilterLogEvents", "logs:GetLogEvents", "logs:DescribeLogStreams", "logs:PutRetentionPolicy"], Resource = "arn:aws:logs:${local.region}:${local.account}:log-group:/aws/lambda/perchkit-app-*" }
  ] })
}
output "private_gateway_policy" {
  description = "Permissions for a dedicated private host. The public origin secret remains in the Lambda environment."
  value = jsonencode({
    Version = "2012-10-17"
    Statement = concat(jsondecode(aws_iam_role_policy.gateway.policy).Statement, [{
      Effect   = "Allow"
      Action   = "dynamodb:GetItem"
      Resource = aws_dynamodb_table.db.arn
      Condition = {
        "ForAllValues:StringEquals" = {
          "dynamodb:LeadingKeys" = ["MANAGEMENT_USERS"]
          "dynamodb:Attributes"  = ["pk", "sk", "ID", "CanCreate", "Disabled"]
        }
        "Null"                 = { "dynamodb:LeadingKeys" = "false", "dynamodb:Attributes" = "false" }
        "StringEqualsIfExists" = { "dynamodb:Select" = "SPECIFIC_ATTRIBUTES" }
      }
    }])
  })
}
