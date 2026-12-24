# AWS で API と画面を動かす環境（見せるときだけ作り、使わないときは terraform destroy で消す）。
# ローカル開発用の Cognito（infra/cognito-local/）とは state もリソースも分ける（DB が別なので、ユーザーも画像も混ぜない）

terraform {
  required_version = ">= 1.12"

  required_providers {
    aws = {
      source  = "hashicorp/aws"
      version = "~> 6.0"
    }
    random = {
      source  = "hashicorp/random"
      version = "~> 3.7"
    }
  }

  # state はローカル（terraform.tfstate）に置く。DB のパスワードなどが入るので git に入れない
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
