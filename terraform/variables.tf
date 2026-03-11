variable "aws_region" {
  description = "AWS region for this deployment."
  type        = string
  default     = "ap-northeast-1"
}

variable "project_name" {
  description = "Project name prefix for AWS resources."
  type        = string
  default     = "go-terraform-api"
}
