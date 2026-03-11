# もし新しいlambda functionを追加する場合は、localsに追加してください。
# lambda_functions = toset(["user", "book"])
locals {
  lambda_functions = toset(["user", "book"])
  api_name         = var.project_name
}

resource "aws_lambda_function" "functions" {
  for_each = local.lambda_functions

  function_name = "${local.api_name}-${each.key}"
  runtime       = "provided.al2023"
  handler       = "bootstrap"
  role          = aws_iam_role.lambda_role.arn

  # zipファイルを指定
  filename = "artifacts/${each.key}.zip"
  # zipファイルのハッシュを指定
  source_code_hash = filebase64sha256("artifacts/${each.key}.zip")
}

# api gatewayからlambda functionを呼び出すための権限を追加
resource "aws_lambda_permission" "api" {
  for_each = local.lambda_functions

  statement_id  = "AllowAPIGatewayInvoke-${each.key}"
  action        = "lambda:InvokeFunction"
  function_name = aws_lambda_function.functions[each.key].function_name
  principal     = "apigateway.amazonaws.com"
  source_arn    = "${aws_apigatewayv2_api.api.execution_arn}/*/*"
}
