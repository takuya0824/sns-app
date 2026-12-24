output "app_url" {
  description = "アプリの URL"
  value       = local.app_origin
}

output "ecr_repository_url" {
  description = "API のイメージを push する先"
  value       = aws_ecr_repository.api.repository_url
}

output "frontend_bucket" {
  description = "画面のビルド結果を置くバケット"
  value       = aws_s3_bucket.frontend.bucket
}

output "cloudfront_distribution_id" {
  description = "キャッシュを消すときに使う"
  value       = aws_cloudfront_distribution.main.id
}

output "ecs_cluster" {
  value = aws_ecs_cluster.main.name
}

output "ecs_service" {
  value = aws_ecs_service.api.name
}

# スキーマを当てる 1 回だけのタスク（README の手順で aws ecs run-task に渡す）
output "db_init_run_task" {
  value = {
    task_definition = aws_ecs_task_definition.db_init.family
    subnets         = aws_subnet.public[*].id
    security_group  = aws_security_group.api.id
  }
}

# GitHub Actions のデプロイで使う値。GitHub のリポジトリの変数に登録する
output "github_variables" {
  value = <<-EOT
    AWS_DEPLOY_ROLE_ARN=${aws_iam_role.deploy.arn}
    ECR_REPOSITORY_URL=${aws_ecr_repository.api.repository_url}
    ECS_CLUSTER=${aws_ecs_cluster.main.name}
    ECS_SERVICE=${aws_ecs_service.api.name}
    FRONTEND_BUCKET=${aws_s3_bucket.frontend.bucket}
    CLOUDFRONT_DISTRIBUTION_ID=${aws_cloudfront_distribution.main.id}
  EOT
}

# GitHub の Secret（AWS_ACCOUNT_ID）に登録する値。デプロイのログでアカウント ID を伏せるために使う
output "aws_account_id" {
  value = data.aws_caller_identity.current.account_id
}
