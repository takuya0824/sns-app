// API（ALB）向け: /api/posts の /api を外して、Go のルート（/posts）にする（ローカルの Vite のプロキシと同じ）
function handler(event) {
  var request = event.request;
  request.uri = request.uri.replace(/^\/api/, "");
  return request;
}
