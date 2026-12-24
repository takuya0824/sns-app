output "user_pool_id" {
  value = aws_cognito_user_pool.this.id
}

# .env の COGNITO_CLIENT_ID
output "client_id" {
  value = aws_cognito_user_pool_client.api.id
}

# .env の COGNITO_CLIENT_SECRET（表示するには: terraform output -raw client_secret）
output "client_secret" {
  value     = aws_cognito_user_pool_client.api.client_secret
  sensitive = true
}

# .env の JWKS_URL
output "jwks_url" {
  value = "https://cognito-idp.${var.region}.amazonaws.com/${aws_cognito_user_pool.this.id}/.well-known/jwks.json"
}

