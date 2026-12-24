# API: ECR → ECS Fargate（ARM64、タスク 1 つ）← ALB ← CloudFront

resource "aws_ecr_repository" "api" {
  name                 = "${var.project}-api"
  image_tag_mutability = "MUTABLE"
  # terraform destroy のときは、イメージが残っていても消す
  force_delete = true

  image_scanning_configuration {
    scan_on_push = true
  }
}

# 古いイメージは 10 個まで残す
resource "aws_ecr_lifecycle_policy" "api" {
  repository = aws_ecr_repository.api.name
  policy = jsonencode({
    rules = [{
      rulePriority = 1
      description  = "keep last 10 images"
      selection = {
        tagStatus   = "any"
        countType   = "imageCountMoreThan"
        countNumber = 10
      }
      action = { type = "expire" }
    }]
  })
}

resource "aws_cloudwatch_log_group" "api" {
  name              = "/ecs/${var.project}-api"
  retention_in_days = 14
}

# --- ALB（CloudFront からの HTTP を受けて ECS に渡す） ---

# CloudFront が ALB へのリクエストに付ける秘密のヘッダーの値。
# セキュリティグループは CloudFront 全体（ほかの人の配信を含む）からの通信を通すので、このヘッダーでこの配信からだと確かめる
resource "random_password" "origin_verify" {
  length  = 32
  special = false
}

resource "aws_lb" "main" {
  name               = var.project
  load_balancer_type = "application"
  security_groups    = [aws_security_group.alb.id]
  subnets            = aws_subnet.public[*].id
}

resource "aws_lb_target_group" "api" {
  name        = "${var.project}-api"
  port        = local.api_port
  protocol    = "HTTP"
  target_type = "ip"
  vpc_id      = aws_vpc.main.id

  # GET /health（認証なしで 200 を返す。DB には問い合わせない）
  health_check {
    path                = "/health"
    matcher             = "200"
    healthy_threshold   = 2
    unhealthy_threshold = 3
    interval            = 15
  }

  deregistration_delay = 30
}

# 秘密のヘッダーがないリクエストは 403 にする
resource "aws_lb_listener" "http" {
  load_balancer_arn = aws_lb.main.arn
  port              = 80
  protocol          = "HTTP"

  default_action {
    type = "fixed-response"

    fixed_response {
      content_type = "text/plain"
      message_body = "Forbidden"
      status_code  = "403"
    }
  }
}

resource "aws_lb_listener_rule" "from_cloudfront" {
  listener_arn = aws_lb_listener.http.arn
  priority     = 1

  action {
    type             = "forward"
    target_group_arn = aws_lb_target_group.api.arn
  }

  condition {
    http_header {
      http_header_name = "X-Origin-Verify"
      values           = [random_password.origin_verify.result]
    }
  }
}

# --- IAM ---

data "aws_iam_policy_document" "ecs_tasks_assume" {
  statement {
    actions = ["sts:AssumeRole"]
    principals {
      type        = "Service"
      identifiers = ["ecs-tasks.amazonaws.com"]
    }
  }
}

# タスクの起動に使うロール（ECR からの取得・ログ・DB のパスワードと Cognito のクライアントシークレットの読み取り）
resource "aws_iam_role" "api_execution" {
  name               = "${var.project}-api-execution"
  assume_role_policy = data.aws_iam_policy_document.ecs_tasks_assume.json
}

resource "aws_iam_role_policy_attachment" "api_execution" {
  role       = aws_iam_role.api_execution.name
  policy_arn = "arn:aws:iam::aws:policy/service-role/AmazonECSTaskExecutionRolePolicy"
}

resource "aws_iam_role_policy" "api_execution_secrets" {
  name = "read-secrets"
  role = aws_iam_role.api_execution.id
  policy = jsonencode({
    Version = "2012-10-17"
    Statement = [{
      Effect = "Allow"
      Action = ["secretsmanager:GetSecretValue"]
      Resource = [
        aws_secretsmanager_secret.db_password.arn,
        aws_secretsmanager_secret.cognito_client_secret.arn,
      ]
    }]
  })
}

# API が使うロール（画像のバケットだけ。Cognito の API はクライアントシークレットとアクセストークンで呼ぶので権限は要らない）
resource "aws_iam_role" "api_task" {
  name               = "${var.project}-api-task"
  assume_role_policy = data.aws_iam_policy_document.ecs_tasks_assume.json
}

resource "aws_iam_role_policy" "api_task_images" {
  name = "images"
  role = aws_iam_role.api_task.id
  policy = jsonencode({
    Version = "2012-10-17"
    Statement = [
      {
        # PutObject: 署名付き POST の発行。GetObject: 存在の確認（HeadObject）。DeleteObject: 古い画像の削除
        Effect   = "Allow"
        Action   = ["s3:PutObject", "s3:GetObject", "s3:DeleteObject"]
        Resource = "${aws_s3_bucket.images.arn}/*"
      },
      {
        # 画像がないときに、HeadObject が 403 ではなく 404 を返すようにする
        Effect   = "Allow"
        Action   = ["s3:ListBucket"]
        Resource = aws_s3_bucket.images.arn
      },
    ]
  })
}

# --- ECS ---

resource "aws_ecs_cluster" "main" {
  name = var.project
}

resource "aws_ecs_task_definition" "api" {
  family                   = "${var.project}-api"
  requires_compatibilities = ["FARGATE"]
  network_mode             = "awsvpc"
  cpu                      = 256
  memory                   = 512
  execution_role_arn       = aws_iam_role.api_execution.arn
  task_role_arn            = aws_iam_role.api_task.arn

  # Dockerfile のイメージは docker build --platform linux/arm64 で作る
  runtime_platform {
    operating_system_family = "LINUX"
    cpu_architecture        = "ARM64"
  }

  container_definitions = jsonencode([{
    name         = "api"
    image        = "${aws_ecr_repository.api.repository_url}:${var.api_image_tag}"
    essential    = true
    portMappings = [{ containerPort = local.api_port, protocol = "tcp" }]

    # .env と同じ名前の環境変数（.env.example を参照）
    environment = [
      { name = "GIN_MODE", value = "release" },
      { name = "API_PORT", value = tostring(local.api_port) },
      { name = "DB_USERNAME", value = local.db_user },
      { name = "DB_HOST", value = aws_db_instance.main.address },
      { name = "DB_PORT", value = tostring(aws_db_instance.main.port) },
      { name = "DB_NAME", value = local.db_name },
      { name = "COGNITO_CLIENT_ID", value = aws_cognito_user_pool_client.api.id },
      { name = "JWKS_URL", value = "https://cognito-idp.${var.region}.amazonaws.com/${aws_cognito_user_pool.main.id}/.well-known/jwks.json" },
      { name = "S3_BUCKET", value = aws_s3_bucket.images.bucket },
      { name = "MEDIA_URL", value = local.media_url },
      { name = "ALLOWED_ORIGIN", value = local.app_origin },
    ]
    secrets = [
      { name = "DB_PASSWORD", valueFrom = aws_secretsmanager_secret.db_password.arn },
      { name = "COGNITO_CLIENT_SECRET", valueFrom = aws_secretsmanager_secret.cognito_client_secret.arn },
    ]

    logConfiguration = {
      logDriver = "awslogs"
      options = {
        "awslogs-group"         = aws_cloudwatch_log_group.api.name
        "awslogs-region"        = var.region
        "awslogs-stream-prefix" = "api"
      }
    }
  }])
}

resource "aws_ecs_service" "api" {
  name            = "api"
  cluster         = aws_ecs_cluster.main.id
  task_definition = aws_ecs_task_definition.api.arn
  desired_count   = 1
  launch_type     = "FARGATE"

  network_configuration {
    subnets          = aws_subnet.public[*].id
    security_groups  = [aws_security_group.api.id]
    assign_public_ip = true
  }

  load_balancer {
    target_group_arn = aws_lb_target_group.api.arn
    container_name   = "api"
    container_port   = local.api_port
  }

  # 新しいタスクが起動しなければ、前のタスク定義に戻す
  deployment_circuit_breaker {
    enable   = true
    rollback = true
  }

  depends_on = [aws_lb_listener_rule.from_cloudfront]
}

# --- スキーマを当てる 1 回だけのタスク（RDS を作った後に、README の手順で手で動かす） ---
# db/init/01_schema.sql を環境変数で渡し、mysql のクライアントで実行する（CREATE TABLE IF NOT EXISTS なので、2 回動かしても同じ）

resource "aws_ecs_task_definition" "db_init" {
  family                   = "${var.project}-db-init"
  requires_compatibilities = ["FARGATE"]
  network_mode             = "awsvpc"
  cpu                      = 256
  memory                   = 512
  execution_role_arn       = aws_iam_role.api_execution.arn

  runtime_platform {
    operating_system_family = "LINUX"
    cpu_architecture        = "ARM64"
  }

  container_definitions = jsonencode([{
    name      = "db-init"
    image     = "public.ecr.aws/docker/library/mysql:8.4"
    essential = true
    command = ["sh", "-c",
    "printf '%s' \"$SCHEMA\" | mysql -h \"$DB_HOST\" -u \"$DB_USERNAME\" --default-character-set=utf8mb4 \"$DB_NAME\""]

    environment = [
      { name = "DB_HOST", value = aws_db_instance.main.address },
      { name = "DB_USERNAME", value = local.db_user },
      { name = "DB_NAME", value = local.db_name },
      { name = "SCHEMA", value = file("${path.module}/../../db/init/01_schema.sql") },
    ]
    # mysql のクライアントは、パスワードを環境変数 MYSQL_PWD から読む
    secrets = [
      { name = "MYSQL_PWD", valueFrom = aws_secretsmanager_secret.db_password.arn },
    ]

    logConfiguration = {
      logDriver = "awslogs"
      options = {
        "awslogs-group"         = aws_cloudwatch_log_group.api.name
        "awslogs-region"        = var.region
        "awslogs-stream-prefix" = "db-init"
      }
    }
  }])
}
