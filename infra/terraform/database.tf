# RDS for MySQL 8.4（シングル AZ・小さいインスタンス 1 台、プライベートサブネット）
# マスターパスワードは Terraform で作って Secrets Manager に入れ、ECS がタスクの起動時に環境変数 DB_PASSWORD へ入れる
# （RDS 管理のパスワードは 7 日ごとに自動で変わり、起動中のタスクが古いパスワードのままになるため使わない）

resource "random_password" "db" {
  length = 32
  # DSN（user:password@tcp(...)）にそのまま入れるので、記号は使わない
  special = false
}

resource "aws_secretsmanager_secret" "db_password" {
  name                    = "${var.project}/db-password"
  recovery_window_in_days = 0
}

resource "aws_secretsmanager_secret_version" "db_password" {
  secret_id     = aws_secretsmanager_secret.db_password.id
  secret_string = random_password.db.result
}

resource "aws_db_subnet_group" "main" {
  name       = var.project
  subnet_ids = aws_subnet.private[*].id
}

resource "aws_db_parameter_group" "main" {
  name   = "${var.project}-mysql84"
  family = "mysql8.4"

  # ローカル（compose.yaml の TZ: Asia/Tokyo）と同じく、NOW() を日本時間にする。
  # DSN の loc=Asia/Tokyo と合わせないと、ログアウトの判定（signed_out_at と iat の比較）が 9 時間ずれる
  parameter {
    name  = "time_zone"
    value = "Asia/Tokyo"
  }

  # API は TLS を使わずに接続する（RDS の証明書は OS の信頼する CA にないため）。
  # 通信は VPC の中だけで、RDS はプライベートサブネットにあり、ECS のタスクからしか届かない
  parameter {
    name  = "require_secure_transport"
    value = "0"
  }
}

resource "aws_db_instance" "main" {
  identifier     = var.project
  engine         = "mysql"
  engine_version = "8.4"

  instance_class         = "db.t4g.micro"
  allocated_storage      = 20
  storage_type           = "gp3"
  storage_encrypted      = true
  multi_az               = false
  publicly_accessible    = false
  db_subnet_group_name   = aws_db_subnet_group.main.name
  parameter_group_name   = aws_db_parameter_group.main.name
  vpc_security_group_ids = [aws_security_group.db.id]

  db_name  = local.db_name
  username = local.db_user
  password = random_password.db.result

  backup_retention_period    = 1
  auto_minor_version_upgrade = true

  # 見せるときだけ作る環境なので、terraform destroy でデータごと消す（スナップショットを残さない）
  skip_final_snapshot = true
}
