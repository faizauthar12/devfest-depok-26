"""Set one user's generated-photo count back to 0. Usage: python3 scripts/reset_renders.py <project_id> <email>"""
import json, os, subprocess, sys, urllib.request

project, email = sys.argv[1], sys.argv[2]
env = dict(os.environ, CLOUDSDK_CORE_PROJECT=project)
token = subprocess.check_output(["gcloud", "auth", "print-access-token"], text=True, env=env).strip()
headers = {"Authorization": "Bearer " + token, "x-goog-user-project": project, "Content-Type": "application/json"}


def call(method, url, body):
    req = urllib.request.Request(url, data=json.dumps(body).encode(), method=method, headers=headers)
    with urllib.request.urlopen(req, timeout=30) as res:
        return json.load(res)


users = call("POST", f"https://identitytoolkit.googleapis.com/v1/projects/{project}/accounts:lookup", {"email": [email]}).get("users", [])
if not users:
    sys.exit(f"no Firebase user with email {email}")
uid = users[0]["localId"]
doc = f"https://firestore.googleapis.com/v1/projects/{project}/databases/(default)/documents/users/{uid}"
# updateMask keeps consentAt; only the count changes.
out = call("PATCH", doc + "?updateMask.fieldPaths=renders", {"fields": {"renders": {"integerValue": "0"}}})
print("renders =", out["fields"]["renders"]["integerValue"])
