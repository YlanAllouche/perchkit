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
