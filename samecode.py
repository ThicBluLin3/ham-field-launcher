"""Checks that a signed Windows program is an unsigned one plus a signature.

Usage: python3 samecode.py unsigned.exe signed.exe
Signing changes two header fields, the checksum and the signature's place, and
adds the signature at the end. Everything else has to match.
"""
import struct
import sys


def split(path):
    """Return the program without its signature, and the signature."""
    b = bytearray(open(path, "rb").read())
    pe = struct.unpack_from("<I", b, 0x3C)[0]
    if b[:2] != b"MZ" or b[pe:pe + 4] != b"PE\0\0":
        sys.exit(f"{path} is not a Windows program")
    opt = pe + 24
    dirs = opt + (112 if struct.unpack_from("<H", b, opt)[0] == 0x20B else 96)
    entry = dirs + 4 * 8  # the fifth directory holds the signature
    at, size = struct.unpack_from("<II", b, entry)
    if size and at + size != len(b):
        sys.exit(f"{path} has something after its signature")
    sig = bytes(b[at:]) if size else b""
    b[opt + 64:opt + 68] = bytes(4)
    b[entry:entry + 8] = bytes(8)
    return bytes(b[:at] if size else b), sig


plain, old = split(sys.argv[1])
signed, sig = split(sys.argv[2])
if old:
    sys.exit(f"{sys.argv[1]} is already signed")
if not sig:
    sys.exit(f"{sys.argv[2]} is not signed")
if signed != plain + bytes(-len(plain) % 8):  # signing fills up to 8 bytes
    sys.exit("The signed file is not this build. Sign a fresh copy of dist/HamFieldLauncher.exe.")
print("the signed file is this build plus a signature")
