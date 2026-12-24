// 画面（S3）向け: 拡張子のないパス（/profile/1・/following など、React Router の URL）は index.html を返す。
// /assets/index-xxx.js などのファイルはそのまま返す
function handler(event) {
  var request = event.request;
  if (request.uri.indexOf(".") === -1) {
    request.uri = "/index.html";
  }
  return request;
}
