const { test } = require("node:test");
const assert = require("node:assert/strict");
const vm = require("node:vm");
const fs = require("node:fs");
const handler = vm.runInNewContext(fs.readFileSync(__dirname + "/../terraform/routing.js","utf8")+";handler");
function request(uri) { return handler({request:{uri}}); }
test("static paths are isolated from release objects", () => {
  assert.equal(request("/demo/").uri, "/public/demo/index.html");
  assert.equal(request("/demo/css/style.css").uri, "/public/demo/css/style.css");
  assert.equal(request("/demo").headers.location.value, "/demo/");
  for (const bad of ["/", "/../", "/demo/%2E%2e/foo", "//external", "/demo/%2Ffoo"]) {
    assert.equal(request(bad).statusCode, 404);
  }
});
test("public HTML logs omit raw viewer and URL data", () => {
  const logs = [];
  const nav = vm.runInNewContext(fs.readFileSync(__dirname + "/../terraform/navigation.js","utf8")+";handler", {console:{log: line=>logs.push(line)}});
  const response = {statusCode:200,headers:{
    "x-amz-meta-perchkit-app":{value:"site"},
    "x-amz-meta-perchkit-release":{value:"3"},
    "x-amz-meta-perchkit-version":{value:"20261230-ABC"},
    "content-type":{value:"text/html; charset=utf-8"}
  }};
  const request = {method:"GET",uri:"/site/private",headers:{"user-agent":{value:"Linux Firefox/90 private"}}};
  assert.equal(nav({request,response}),response);
  response.headers["content-type"].value="text/css";
  nav({request,response});
  assert.equal(logs.length,1);
  assert.equal(JSON.parse(logs[0].slice("PK_NAV ".length)).releaseNumber, 3);
  assert.ok(!logs[0].includes("private"));
  assert.ok(logs[0].includes("Firefox"));
});
