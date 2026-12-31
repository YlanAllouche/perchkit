"""Test a real synthetic grant on the bundled RSVP app, and always revoke it."""
import json
import subprocess
import urllib.parse as url
import urllib.request as http
from urllib.error import HTTPError
from http.cookiejar import CookieJar


def cli(*args):
    return json.loads(subprocess.check_output(["perchkit", *args, "--json"]))


def request(path, expected, body=None):
    data = None if body is None else json.dumps(body).encode()
    req = http.Request(base + path, data, headers={"Content-Type": "application/json", "Origin": origin})
    try:
        response = client.open(req, timeout=40)
    except HTTPError as error:
        response = error
    with response:
        print(req.get_method(), path or "/", response.code, flush=True)
        if response.code != expected:
            raise RuntimeError(f"Expected {expected}, got {response.code}")
        return response.read()


if __name__ == "__main__":
    app = cli("status", "rsvp")
    assert app["access"] == "link"
    base = app["url"]
    origin = "https://" + url.urlsplit(base).netloc
    client = http.build_opener(http.HTTPCookieProcessor(CookieJar()))
    request("", 404)
    grant = cli("share", "rsvp", "--label", "Integration check", "--max-uses", "1", "--expires", "1h")
    try:
        landing, token = url.urldefrag(grant["url"])
        assert landing == base + "i" and len(token) == 22
        request("i", 200)
        request("i", 428, {"token": token})
        request("", 404)
        request("i", 204, {"token": token, "confirmed": True})
        request("i", 404, {"token": token})
        request("", 200)
        info = json.loads(request("api/rsvp", 200))
        assert info == {"answer": None, "grant": grant["id"]}
        request("api/rsvp", 412, {"answer": "yes", "expectedGrant": "wrong"})
        request("api/rsvp", 200, {"answer": "yes", "expectedGrant": grant["id"]})
        request("api/rsvp", 409, {"answer": "no"})
        assert json.loads(request("api/rsvp", 200))["answer"] == "yes"
    finally:
        cli("revoke", "rsvp", "--id", grant["id"])
    request("api/rsvp", 404)
