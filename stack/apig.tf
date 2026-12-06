resource "aws_api_gateway_rest_api" "main" {
  name        = "ale-trail-api-${var.env}"
  description = "Ale Trail (${var.env})"

  disable_execute_api_endpoint = false

  endpoint_configuration {
    types = ["REGIONAL"]
  }
}

resource "aws_api_gateway_deployment" "main" {
  rest_api_id = aws_api_gateway_rest_api.main.id

  triggers = {
    redeployment = sha1(jsonencode([
      aws_api_gateway_resource.api,

      # /stashes
      aws_api_gateway_resource.stashes,
      aws_api_gateway_method.list_stashes,
      aws_api_gateway_integration.list_stashes,

      # /stashes/locations
      aws_api_gateway_resource.locations,
      aws_api_gateway_method.list_locations,
      aws_api_gateway_integration.list_locations,

      # /stashes/{date}
      aws_api_gateway_resource.date,
      aws_api_gateway_method.get_stash,
      aws_api_gateway_integration.get_stash,
      aws_api_gateway_method.head_stash,
      aws_api_gateway_integration.head_stash,

      # /stashes/{date}/location
      aws_api_gateway_resource.location,
      aws_api_gateway_method.get_location,
      aws_api_gateway_method.put_location,
      aws_api_gateway_integration.get_location,
      aws_api_gateway_integration.put_location,

      # /stashes/{date}/stasherV2
      aws_api_gateway_resource.stasher_v2,
      aws_api_gateway_method.set_stasher_v2,
      aws_api_gateway_integration.set_stasher_v2,
      aws_api_gateway_method.delete_stasher,
      aws_api_gateway_integration.delete_stasher,

      # /stashes/{date}/reports
      aws_api_gateway_resource.reports,
      aws_api_gateway_method.put_stash_report,
      aws_api_gateway_integration.put_stash_report,
      aws_api_gateway_method.list_stash_reports,
      aws_api_gateway_integration.list_stash_reports,
    ]))
  }

  lifecycle {
    create_before_destroy = true
  }
}

resource "aws_api_gateway_stage" "stg" {
  deployment_id = aws_api_gateway_deployment.main.id
  rest_api_id   = aws_api_gateway_rest_api.main.id
  stage_name    = "stg"
}

resource "aws_api_gateway_resource" "api" {
  parent_id   = aws_api_gateway_rest_api.main.root_resource_id
  path_part   = "api"
  rest_api_id = aws_api_gateway_rest_api.main.id
}

resource "aws_api_gateway_resource" "stashes" {
  parent_id   = aws_api_gateway_resource.api.id
  path_part   = "stashes"
  rest_api_id = aws_api_gateway_rest_api.main.id
}

resource "aws_api_gateway_resource" "locations" {
  parent_id   = aws_api_gateway_resource.stashes.id
  path_part   = "locations"
  rest_api_id = aws_api_gateway_rest_api.main.id
}

resource "aws_api_gateway_resource" "date" {
  parent_id   = aws_api_gateway_resource.stashes.id
  path_part   = "{date}"
  rest_api_id = aws_api_gateway_rest_api.main.id
}

resource "aws_api_gateway_resource" "location" {
  parent_id   = aws_api_gateway_resource.date.id
  path_part   = "location"
  rest_api_id = aws_api_gateway_rest_api.main.id
}

resource "aws_api_gateway_resource" "stasher_v2" {
  parent_id   = aws_api_gateway_resource.date.id
  path_part   = "stasherV2"
  rest_api_id = aws_api_gateway_rest_api.main.id
}

resource "aws_api_gateway_resource" "reports" {
  parent_id   = aws_api_gateway_resource.date.id
  path_part   = "reports"
  rest_api_id = aws_api_gateway_rest_api.main.id
}