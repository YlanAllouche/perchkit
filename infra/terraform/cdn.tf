data "aws_cloudfront_cache_policy" "disabled" { name = "Managed-CachingDisabled" }
data "aws_cloudfront_origin_request_policy" "api" { name = "Managed-AllViewerExceptHostHeader" }
data "aws_cloudfront_response_headers_policy" "security" { name = "Managed-SecurityHeadersPolicy" }
resource "aws_cloudfront_origin_access_control" "s3" {
  name                              = "perchkit-files"
  origin_access_control_origin_type = "s3"
  signing_behavior                  = "always"
  signing_protocol                  = "sigv4"
}
resource "aws_cloudfront_function" "index" {
  name    = "perchkit-index"
  runtime = "cloudfront-js-2.0"
  publish = true
  code    = file("${path.module}/routing.js")
}
resource "aws_cloudfront_distribution" "apps" {
  enabled         = true
  is_ipv6_enabled = true
  comment         = "Perchkit applications"
  price_class     = "PriceClass_100"
  origin {
    domain_name              = aws_s3_bucket.files.bucket_regional_domain_name
    origin_id                = "public"
    origin_access_control_id = aws_cloudfront_origin_access_control.s3.id
  }
  origin {
    domain_name = trimprefix(aws_apigatewayv2_api.gateway.api_endpoint, "https://")
    origin_id   = "gateway"
    custom_header {
      name  = "x-perchkit-origin"
      value = random_password.origin.result
    }
    custom_origin_config {
      http_port              = 80
      https_port             = 443
      origin_protocol_policy = "https-only"
      origin_ssl_protocols   = ["TLSv1.2"]
    }
  }
  default_cache_behavior {
    target_origin_id           = "public"
    allowed_methods            = ["GET", "HEAD"]
    cached_methods             = ["GET", "HEAD"]
    viewer_protocol_policy     = "redirect-to-https"
    compress                   = true
    cache_policy_id            = data.aws_cloudfront_cache_policy.disabled.id
    response_headers_policy_id = data.aws_cloudfront_response_headers_policy.security.id
    dynamic "function_association" {
      for_each = aws_cloudfront_function.navigation
      content {
        event_type   = "viewer-response"
        function_arn = function_association.value.arn
      }
    }
    function_association {
      event_type   = "viewer-request"
      function_arn = aws_cloudfront_function.index.arn
    }
  }
  dynamic "ordered_cache_behavior" {
    for_each = ["s/*", "*/api/*", "*/api"]
    content {
      path_pattern               = ordered_cache_behavior.value
      target_origin_id           = "gateway"
      allowed_methods            = ["GET", "HEAD", "OPTIONS", "PUT", "POST", "PATCH", "DELETE"]
      cached_methods             = ["GET", "HEAD"]
      viewer_protocol_policy     = "https-only"
      cache_policy_id            = data.aws_cloudfront_cache_policy.disabled.id
      origin_request_policy_id   = data.aws_cloudfront_origin_request_policy.api.id
      response_headers_policy_id = data.aws_cloudfront_response_headers_policy.security.id
    }
  }
  restrictions {
    geo_restriction { restriction_type = "none" }
  }
  viewer_certificate { cloudfront_default_certificate = true }
}
resource "aws_s3_bucket_policy" "public_via_cdn" {
  bucket = aws_s3_bucket.files.id
  policy = jsonencode({ Version = "2012-10-17", Statement = [
    { Effect = "Allow", Principal = { Service = "cloudfront.amazonaws.com" }, Action = "s3:GetObject", Resource = "${aws_s3_bucket.files.arn}/public/*", Condition = { StringEquals = { "AWS:SourceArn" = aws_cloudfront_distribution.apps.arn } } },
    { Effect = "Deny", Principal = "*", Action = "s3:*", Resource = [aws_s3_bucket.files.arn, "${aws_s3_bucket.files.arn}/*"], Condition = { Bool = { "aws:SecureTransport" = "false" } } }
  ] })
  depends_on = [aws_s3_bucket_public_access_block.files]
}

variable "static_activity" {
  type        = bool
  default     = true
  description = "Collect minimal best-effort records for static HTML responses."
}
resource "aws_cloudwatch_log_group" "navigation" {
  count             = var.static_activity ? 1 : 0
  region            = "us-east-1"
  name              = "/aws/cloudfront/function/perchkit-navigation"
  retention_in_days = 30
}
resource "aws_cloudfront_function" "navigation" {
  count      = var.static_activity ? 1 : 0
  name       = "perchkit-navigation"
  runtime    = "cloudfront-js-2.0"
  publish    = true
  code       = file("${path.module}/navigation.js")
  depends_on = [aws_cloudwatch_log_group.navigation]
}
