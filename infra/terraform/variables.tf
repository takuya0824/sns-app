variable "project" {
  description = "リソース名の接頭辞"
  type        = string
  default     = "sns-app"
}

variable "region" {
  description = "AWS のリージョン（util/auth.go の ap-northeast-1 と合わせる）"
  type        = string
  default     = "ap-northeast-1"
}

variable "vpc_cidr" {
  description = "VPC の CIDR"
  type        = string
  default     = "10.0.0.0/16"
}

variable "api_image_tag" {
  description = "ECS で動かす API のイメージのタグ（ECR）"
  type        = string
  default     = "latest"
}

variable "github_oidc_sub_prefix" {
  description = "デプロイを許す GitHub のリポジトリ（OIDC の sub の先頭。gh api repos/<所有者>/<名前>/actions/oidc/customization/sub の sub_claim_prefix）"
  type        = string
  default     = "repo:takuya0824/sns-app"
}
