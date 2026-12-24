// 画像（S3）向け: /media/users/1/... の /media を外して、バケットのキー（users/1/...）にする
function handler(event) {
  var request = event.request;
  request.uri = request.uri.replace(/^\/media/, "");
  return request;
}
