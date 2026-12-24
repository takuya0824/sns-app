# ローカル開発用の Cognito のユーザープール（API を手元で動かすときに使う。LocalStack の無料版には Cognito がないため）。
# 使った分だけの料金なので、作ったまま残す。state はローカル（terraform.tfstate。クライアントシークレットが入るので git に入れない）

terraform {
  required_version = ">= 1.6"

  required_providers {
    aws = {
      source  = "hashicorp/aws"
      version = ">= 5.70"
    }
  }
}

provider "aws" {
  region = var.region

  default_tags {
    tags = {
      Project   = var.project
      ManagedBy = "terraform"
    }
  }
}
