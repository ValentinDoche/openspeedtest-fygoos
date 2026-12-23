"""Fix a .fpk built on Windows: owner root, cmd/* and bin/* 0755, directories 0755, other files 0644.
Strips CRLF from cmd/* scripts. Also rewrites the nested app.tgz, and the manifest checksum (its MD5)
to match. Usage: python fixperms.py app.fpk"""
import hashlib, io, re, sys, tarfile

def fix(ti):
    ti.uid = ti.gid = 0
    ti.uname = ti.gname = "root"
    exe = ti.name.startswith(("cmd/", "bin/", "./bin/")) or "/bin/" in ti.name
    ti.mode = 0o755 if ti.isdir() or exe else 0o644
    return ti

def repack(data, replace={}):
    out = io.BytesIO()
    with tarfile.open(fileobj=io.BytesIO(data), mode="r:gz") as t, \
         tarfile.open(fileobj=out, mode="w:gz", format=tarfile.GNU_FORMAT) as o:
        for m in t.getmembers():
            b = t.extractfile(m).read() if m.isfile() else None
            if m.isfile() and m.name.removeprefix("./").startswith("cmd/"):
                b = b.replace(b"\r\n", b"\n")  # CRLF breaks the scripts
            if m.name in replace:
                b = replace[m.name]
            if b is not None:
                m.size = len(b)
            o.addfile(fix(m), io.BytesIO(b) if b is not None else None)
    return out.getvalue()

def read(data):
    """app.tgz, the manifest and its checksum, once checked."""
    with tarfile.open(fileobj=io.BytesIO(data), mode="r:gz") as t:
        app, manifest = (t.extractfile(n).read() for n in ("app.tgz", "manifest"))
    found = re.findall(rb"^checksum\s*=\s*(\S+)\s*$", manifest, re.M)
    if found != [md5(app)]:
        sys.exit(f"manifest checksum {found} is not the MD5 of app.tgz, {md5(app)}")
    return app, manifest, found[0]

def md5(b):
    return hashlib.md5(b).hexdigest().encode()

path = sys.argv[1]
data = open(path, "rb").read()
app, manifest, checksum = read(data)  # stops if fnpack no longer writes the MD5
app = repack(app)
data = repack(data, {"app.tgz": app, "manifest": manifest.replace(checksum, md5(app))})
read(data)
open(path, "wb").write(data)
