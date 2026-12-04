import json, subprocess, urllib.request, urllib.error, re, time, os

P = "faiz-devfest-depok-26"
HOST = "devfest-web-z7yv22e7xq-as.a.run.app"
API = "https://" + HOST
TMP = os.environ.get("SMOKE_DIR", os.environ["TMPDIR"])  # needs in.jpg: any face photo
env = dict(os.environ, CLOUDSDK_CORE_ACCOUNT="faizauthar@gmail.com", CLOUDSDK_CORE_PROJECT=P)
tok = subprocess.check_output(["gcloud", "auth", "print-access-token"], text=True, env=env).strip()


def req(m, u, b=None, h=None):
    h = dict(h or {})
    d = b if isinstance(b, (bytes, type(None))) else json.dumps(b).encode()
    if isinstance(b, dict):
        h.setdefault("Content-Type", "application/json")
    r = urllib.request.Request(u, data=d, method=m, headers=h)
    try:
        with urllib.request.urlopen(r, timeout=120) as x:
            return x.status, x.read()
    except urllib.error.HTTPError as e:
        return e.code, e.read()


A = {"Authorization": "Bearer " + tok, "x-goog-user-project": P}

# 1. authorized domain
st, b = req("GET", f"https://identitytoolkit.googleapis.com/admin/v2/projects/{P}/config", h=A)
doms = json.loads(b).get("authorizedDomains", [])
if HOST not in doms:
    st, b = req("PATCH", f"https://identitytoolkit.googleapis.com/admin/v2/projects/{P}/config?updateMask=authorizedDomains",
                {"authorizedDomains": doms + [HOST]}, A)
    print("add authorized domain:", st)
else:
    print("authorized domain already present")

# 2. custom token -> id token for a throwaway user
sa = f"firebase-adminsdk-fbsvc@{P}.iam.gserviceaccount.com"
now = int(time.time())
claims = {"iss": sa, "sub": sa, "aud": "https://identitytoolkit.googleapis.com/google.identity.identitytoolkit.v1.IdentityToolkit",
          "iat": now, "exp": now + 3000, "uid": "smoke-test-user"}
st, b = req("POST", f"https://iamcredentials.googleapis.com/v1/projects/-/serviceAccounts/{sa}:signJwt", {"payload": json.dumps(claims)}, A)
print("signJwt:", st)
if st != 200:
    print(b[:300]); raise SystemExit(1)
custom = json.loads(b)["signedJwt"]
key = re.search(r"AIza[0-9A-Za-z_-]{35}", open(os.path.expanduser("~/Developer/devfest26/.secrets.md")).read()).group(0)
st, b = req("POST", f"https://identitytoolkit.googleapis.com/v1/accounts:signInWithCustomToken?key={key}", {"token": custom, "returnSecureToken": True})
print("exchange for id token:", st)
if st != 200:
    print(b[:300]); raise SystemExit(1)
idt = json.loads(b)["idToken"]
H = {"Authorization": "Bearer " + idt}


def mp(fields, files):
    bd = "----smoke"
    out = b""
    for k, v in fields.items():
        out += f'--{bd}\r\nContent-Disposition: form-data; name="{k}"\r\n\r\n{v}\r\n'.encode()
    for k, (fn, data) in files.items():
        out += f'--{bd}\r\nContent-Disposition: form-data; name="{k}"; filename="{fn}"\r\nContent-Type: image/jpeg\r\n\r\n'.encode() + data + b"\r\n"
    return out + f"--{bd}--\r\n".encode(), {"Content-Type": "multipart/form-data; boundary=" + bd}


img = open(TMP + "/in.jpg", "rb").read()


def call(name, m, path, body=None, hh=None):
    h = dict(H); h.update(hh or {})
    st, b = req(m, API + path, body, h)
    shown = b[:200].decode("utf8", "replace") if b[:1] == b"{" else f"<{len(b)} bytes>"
    print(f"{name}: {st} {shown}")
    return st, b


try:
    bd, hh = mp({"styleId": "fade", "analysis": "{}"}, {"snapshot": ("s.jpg", img)})
    call("1 save before consent (expect 403)", "POST", "/api/looks", bd, hh)
    call("2 consent (expect 200)", "POST", "/api/consent")
    bd, hh = mp({"filter": "all", "measure": json.dumps({"faceRatio": 0.78, "jawRatio": 0.82, "foreheadRatio": 0.3})}, {"image": ("f.jpg", img)})
    call("3 analyze (expect 200)", "POST", "/api/analyze", bd, hh)
    bd, hh = mp({"styleId": "quiff", "analysis": json.dumps({"x": 1})}, {"snapshot": ("s.jpg", img)})
    st, b = call("4 save (expect 201)", "POST", "/api/looks", bd, hh)
    lid = json.loads(b)["id"]
    bd, hh = mp({}, {"frame": ("f.jpg", img)})
    call("5 render (expect 200)", "POST", f"/api/looks/{lid}/render", bd, hh)
    call("6 list (expect 1 look, hasRender true)", "GET", "/api/looks")
    st, b = call("7 render image (expect jpeg)", "GET", f"/api/looks/{lid}/image/render")
    if st == 200:
        open(TMP + "/render.jpg", "wb").write(b)  # kept so a person can look at it
    call("8 snapshot image", "GET", f"/api/looks/{lid}/image/snapshot")
finally:
    call("9 delete all (expect 204)", "DELETE", "/api/looks")
    call("10 list after (expect empty)", "GET", "/api/looks")
    st, _ = req("POST", f"https://identitytoolkit.googleapis.com/v1/accounts:delete?key={key}", {"idToken": idt})
    print("11 delete test user:", st)
    # The user document holds consent and the render count; remove it so the next run starts clean.
    st, _ = req("DELETE", f"https://firestore.googleapis.com/v1/projects/{P}/databases/(default)/documents/users/smoke-test-user", None, A)
    print("12 delete user document:", st)
