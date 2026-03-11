resource "aws_apigatewayv2_api" "api" {

  name = local.api_name

  protocol_type = "HTTP"
}

resource "aws_apigatewayv2_integration" "functions" {
  for_each = local.lambda_functions

  api_id = aws_apigatewayv2_api.api.id

  integration_type = "AWS_PROXY"

  integration_uri = aws_lambda_function.functions[each.key].invoke_arn

  payload_format_version = "2.0"
}

locals {
  api_routes = {
    "list-user" = {
      function_name = "user"
      method        = "GET"
      path          = "/user"
    }
    "get-user" = {
      function_name = "user"
      method        = "GET"
      path          = "/user/{userId}"
    }
    "create-user" = {
      function_name = "user"
      method        = "POST"
      path          = "/user"
    }
    "list-book" = {
      function_name = "book"
      method        = "GET"
      path          = "/book"
    }
    "get-book" = {
      function_name = "book"
      method        = "GET"
      path          = "/book/{bookId}"
    }
    "create-book" = {
      function_name = "book"
      method        = "POST"
      path          = "/book"
    }
  }
}

resource "aws_apigatewayv2_route" "functions" {
  for_each = local.api_routes

  api_id = aws_apigatewayv2_api.api.id

  route_key = "${each.value.method} ${each.value.path}"

  target = "integrations/${aws_apigatewayv2_integration.functions[each.value.function_name].id}"
}

resource "aws_apigatewayv2_stage" "default" {

  api_id = aws_apigatewayv2_api.api.id

  name = "$default"

  auto_deploy = true
}
