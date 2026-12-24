variable "project" {
  description = "リソース名・タグに使うプロジェクト名"
  type        = string
  default     = "sns-app"
}

variable "region" {
  description = "AWS リージョン（util/auth.go の ap-northeast-1 と合わせる）"
  type        = string
  default     = "ap-northeast-1"
}
