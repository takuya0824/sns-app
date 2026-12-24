# API のイメージ。Go でビルドした 1 つのバイナリだけを、シェルもない最小のイメージ（distroless）に入れる
# ECS では ARM64（Graviton）で動かす: docker build --platform linux/arm64 -t sns-app-api .

FROM golang:1.27 AS build
WORKDIR /src
# 依存を先にダウンロードして、コードだけを変えたときはキャッシュを使う
COPY go.mod go.sum ./
RUN go mod download
COPY . .
# CGO を使わない静的なバイナリにする（distroless/static には C のライブラリがない）
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/api .

# CA 証明書（Cognito・S3 への HTTPS に要る）入り。root ではないユーザーで動かす
FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/api /api
ENV API_PORT=8080
EXPOSE 8080
ENTRYPOINT ["/api"]
