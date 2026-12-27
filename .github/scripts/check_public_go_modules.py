#!/usr/bin/env python3
"""Verify that Go modules in go.mod or a download cache are publicly logged."""

import argparse
import base64
from concurrent.futures import ThreadPoolExecutor
from dataclasses import dataclass
import hashlib
from pathlib import Path, PurePosixPath
import re
import sys
import time
from typing import Callable, Sequence
import urllib.error
import urllib.parse
import urllib.request
import zipfile

DEFAULT_SUMDB_URL = "https://sum.golang.org"
DEFAULT_TIMEOUT_SECONDS = 15.0
DEFAULT_WORKERS = 10
DEFAULT_RETRIES = 3
DEFAULT_RETRY_DELAY_SECONDS = 1.0
USER_AGENT = "terraform-provider-databricks-module-check"

KNOWN_DIRECTIVES = frozenset({
    "module",
    "go",
    "toolchain",
    "godebug",
    "require",
    "exclude",
    "replace",
    "retract",
    "tool",
    "ignore",
})
BLOCK_DIRECTIVES = frozenset({
    "godebug",
    "require",
    "exclude",
    "replace",
    "retract",
    "tool",
    "ignore",
})
CACHE_ARTIFACT_SUFFIXES = (
    ".info",
    ".mod",
    ".zip",
    ".ziphash",
    ".lock",
    ".partial",
)
GO_SIMPLE_ESCAPES = {
    "a": "\a",
    "b": "\b",
    "f": "\f",
    "n": "\n",
    "r": "\r",
    "t": "\t",
    "v": "\v",
    "\\": "\\",
    '"': '"',
}
DOMAIN_SEGMENT_RE = re.compile(r"^[a-z0-9][a-z0-9._~-]*$")
PATH_SEGMENT_RE = re.compile(r"^[A-Za-z0-9._~-]+$")
VERSION_RE = re.compile(r"^v[A-Za-z0-9.+-]+$")


class GoModError(ValueError):
    """Raised when go.mod or a download cache cannot be safely verified."""


@dataclass(frozen=True, order=True)
class ModuleRef:
    path: str
    version: str


@dataclass(frozen=True)
class ReplaceRule:
    old_path: str
    old_version: str
    new_path: str
    new_version: str

    @property
    def is_local(self) -> bool:
        return not self.new_version


@dataclass(frozen=True)
class SumdbHashes:
    zip_hash: str | None
    mod_hash: str | None


@dataclass(frozen=True)
class CachedModuleFiles:
    mod_file: Path | None = None
    zip_file: Path | None = None
    ziphash_file: Path | None = None


def escape_proxy_token(value: str) -> str:
    """Escape uppercase letters as '!<lower>' per the Go module proxy protocol."""
    return "".join(f"!{ch.lower()}" if "A" <= ch <= "Z" else ch for ch in value)


def unescape_proxy_token(value: str) -> str:
    """Decode '!<lower>' sequences from a Go module download cache path."""
    chars: list[str] = []
    index = 0
    length = len(value)
    while index < length:
        ch = value[index]
        if ch == "!":
            if index + 1 >= length:
                raise GoModError(f"trailing '!' in escaped cache token '{value}'")
            nxt = value[index + 1]
            if not ("a" <= nxt <= "z"):
                raise GoModError(
                    f"invalid escape '!{nxt}' in cache token '{value}'"
                )
            chars.append(nxt.upper())
            index += 2
            continue
        if "A" <= ch <= "Z":
            raise GoModError(
                f"unescaped uppercase letter '{ch}' in cache token '{value}'"
            )
        chars.append(ch)
        index += 1
    return "".join(chars)


def _decode_go_quoted(line: str, start: int, line_number: int) -> tuple[str, int]:
    """Decode a Go double-quoted string starting at the opening quote."""
    buf = bytearray()
    index = start + 1
    length = len(line)
    while index < length:
        cur = line[index]
        if cur == '"':
            try:
                return buf.decode("utf-8"), index + 1
            except UnicodeDecodeError as err:
                raise GoModError(
                    f"line {line_number}: invalid UTF-8 in quoted string"
                ) from err
        if cur != "\\":
            buf.extend(cur.encode("utf-8"))
            index += 1
            continue
        index += 1
        if index >= length:
            raise GoModError(f"line {line_number}: unterminated escape")
        esc = line[index]
        if esc in GO_SIMPLE_ESCAPES:
            buf.extend(GO_SIMPLE_ESCAPES[esc].encode("utf-8"))
            index += 1
            continue
        if esc == "x":
            hex_str = line[index + 1 : index + 3]
            if len(hex_str) != 2 or not all(c in "0123456789abcdefABCDEF" for c in hex_str):
                raise GoModError(f"line {line_number}: invalid hex escape '\\x{hex_str}'")
            buf.append(int(hex_str, 16))
            index += 3
            continue
        if esc in ("u", "U"):
            width = 4 if esc == "u" else 8
            hex_str = line[index + 1 : index + 1 + width]
            if len(hex_str) != width or not all(
                c in "0123456789abcdefABCDEF" for c in hex_str
            ):
                raise GoModError(
                    f"line {line_number}: invalid unicode escape '\\{esc}{hex_str}'"
                )
            codepoint = int(hex_str, 16)
            if codepoint > 0x10FFFF or 0xD800 <= codepoint <= 0xDFFF:
                raise GoModError(
                    f"line {line_number}: invalid unicode code point '\\{esc}{hex_str}'"
                )
            buf.extend(chr(codepoint).encode("utf-8"))
            index += 1 + width
            continue
        if "0" <= esc <= "7":
            oct_str = line[index : index + 3]
            if len(oct_str) != 3 or not all("0" <= c <= "7" for c in oct_str):
                raise GoModError(f"line {line_number}: invalid octal escape '\\{oct_str}'")
            val = int(oct_str, 8)
            if val > 255:
                raise GoModError(f"line {line_number}: octal escape exceeds 255")
            buf.append(val)
            index += 3
            continue
        raise GoModError(f"line {line_number}: unsupported escape '\\{esc}'")
    raise GoModError(f"line {line_number}: unterminated quoted string")


def _tokenize_line(line: str, line_number: int) -> list[tuple[str, bool]]:
    """Tokenize one go.mod line into (value, was_quoted) pairs."""
    tokens: list[tuple[str, bool]] = []
    index = 0
    length = len(line)
    while index < length:
        ch = line[index]
        if ch in " \t\r":
            index += 1
            continue
        if ch == "/" and index + 1 < length and line[index + 1] == "/":
            break
        if ch in "()":
            tokens.append((ch, False))
            index += 1
            continue
        if ch == '"':
            value, index = _decode_go_quoted(line, index, line_number)
            tokens.append((value, True))
            continue
        if ch == "`":
            end = line.find("`", index + 1)
            if end == -1:
                raise GoModError(f"line {line_number}: unterminated raw string")
            tokens.append((line[index + 1 : end], True))
            index = end + 1
            continue
        start = index
        while index < length:
            cur = line[index]
            if cur in ' \t\r()"' or cur == "`":
                break
            if cur == "/" and index + 1 < length and line[index + 1] == "/":
                break
            index += 1
        tokens.append((line[start:index], False))
    return tokens


def _parse_entry(
    directive: str,
    tokens: Sequence[tuple[str, bool]],
    line_number: int,
    requires: list[ModuleRef],
    replaces: list[ReplaceRule],
) -> None:
    if not tokens:
        return
    if directive == "require":
        if len(tokens) != 2:
            raise GoModError(
                f"line {line_number}: require expects '<module> <version>'"
            )
        requires.append(ModuleRef(path=tokens[0][0], version=tokens[1][0]))
        return
    if directive != "replace":
        return

    arrow_indices = [
        i for i, (val, quoted) in enumerate(tokens) if not quoted and val == "=>"
    ]
    if len(arrow_indices) != 1:
        raise GoModError(f"line {line_number}: replace expects a single '=>'")
    arrow = arrow_indices[0]
    left = [val for val, _ in tokens[:arrow]]
    right = [val for val, _ in tokens[arrow + 1 :]]
    if len(left) not in (1, 2) or len(right) not in (1, 2):
        raise GoModError(f"line {line_number}: invalid replace directive")
    old_path = left[0]
    old_version = left[1] if len(left) == 2 else ""
    new_path = right[0]
    new_version = right[1] if len(right) == 2 else ""
    replaces.append(
        ReplaceRule(
            old_path=old_path,
            old_version=old_version,
            new_path=new_path,
            new_version=new_version,
        )
    )


def parse_go_mod(text: str) -> tuple[list[ModuleRef], list[ReplaceRule]]:
    """Parse require and replace directives from go.mod text."""
    requires: list[ModuleRef] = []
    replaces: list[ReplaceRule] = []
    active_block: str | None = None

    for line_number, line in enumerate(text.splitlines(), start=1):
        tokens = _tokenize_line(line, line_number)
        if not tokens:
            continue

        if active_block is not None:
            if any(not quoted and val == "(" for val, quoted in tokens):
                raise GoModError(f"line {line_number}: unexpected '(' inside block")
            close_indices = [
                i for i, (val, quoted) in enumerate(tokens) if not quoted and val == ")"
            ]
            if len(close_indices) > 1:
                raise GoModError(f"line {line_number}: multiple ')' on one line")
            if close_indices:
                close_idx = close_indices[0]
                if close_idx != len(tokens) - 1:
                    raise GoModError(f"line {line_number}: unexpected tokens after ')'")
                _parse_entry(
                    active_block, tokens[:close_idx], line_number, requires, replaces
                )
                active_block = None
            else:
                _parse_entry(active_block, tokens, line_number, requires, replaces)
            continue

        directive, quoted = tokens[0]
        if quoted or directive not in KNOWN_DIRECTIVES:
            raise GoModError(f"line {line_number}: unknown directive '{directive}'")
        rest = tokens[1:]
        if not rest:
            raise GoModError(f"line {line_number}: directive '{directive}' has no body")

        if not rest[0][1] and rest[0][0] == "(":
            if directive not in BLOCK_DIRECTIVES:
                raise GoModError(
                    f"line {line_number}: directive '{directive}' does not take a block"
                )
            inner = rest[1:]
            if any(not q and v == "(" for v, q in inner):
                raise GoModError(f"line {line_number}: unexpected nested '('")
            close_indices = [i for i, (v, q) in enumerate(inner) if not q and v == ")"]
            if len(close_indices) > 1:
                raise GoModError(f"line {line_number}: multiple ')' on one line")
            if close_indices:
                close_idx = close_indices[0]
                if close_idx != len(inner) - 1:
                    raise GoModError(f"line {line_number}: unexpected tokens after ')'")
                _parse_entry(
                    directive, inner[:close_idx], line_number, requires, replaces
                )
            else:
                if inner:
                    _parse_entry(directive, inner, line_number, requires, replaces)
                active_block = directive
            continue

        if any(not q and v in ("(", ")") for v, q in rest):
            raise GoModError(
                f"line {line_number}: unexpected parenthesis in '{directive}'"
            )
        _parse_entry(directive, rest, line_number, requires, replaces)

    if active_block is not None:
        raise GoModError(f"unclosed '{active_block} (' block at end of file")
    return requires, replaces


def _validate_local_replace_path(rule: ReplaceRule) -> None:
    target = rule.new_path
    if not target or "\\" in target:
        raise GoModError(f"unsafe local replace for {rule.old_path}: '{target}'")
    if target != "." and not target.startswith("./"):
        raise GoModError(
            f"local replace for {rule.old_path} must stay within the repo: '{target}'"
        )
    parts = PurePosixPath(target).parts
    if ".." in parts:
        raise GoModError(
            f"local replace for {rule.old_path} must not traverse upward: '{target}'"
        )


def collect_modules_to_verify(
    requires: Sequence[ModuleRef],
    replaces: Sequence[ReplaceRule],
) -> list[ModuleRef]:
    """Resolve effective remote module versions that Go may download."""
    exact_replaces: dict[tuple[str, str], ReplaceRule] = {}
    wildcard_replaces: dict[str, ReplaceRule] = {}

    for rule in replaces:
        if rule.is_local:
            _validate_local_replace_path(rule)
        if rule.old_version:
            exact_replaces[(rule.old_path, rule.old_version)] = rule
        else:
            wildcard_replaces[rule.old_path] = rule

    modules: set[ModuleRef] = set()
    for req in requires:
        rule = exact_replaces.get((req.path, req.version)) or wildcard_replaces.get(
            req.path
        )
        if rule is None:
            modules.add(req)
        elif not rule.is_local:
            modules.add(ModuleRef(path=rule.new_path, version=rule.new_version))

    # Verify every remote replace target too, including replacements for
    # transitive dependencies that are not listed in require.
    for rule in replaces:
        if not rule.is_local:
            modules.add(ModuleRef(path=rule.new_path, version=rule.new_version))

    return sorted(modules)


def _read_confined_go_mod(mod_path: Path, root_dir: Path) -> str:
    """Read mod_path only if it is a regular file confined within root_dir."""
    if mod_path.is_symlink():
        raise GoModError(f"manifest must not be a symlink: '{mod_path}'")
    resolved = mod_path.resolve()
    try:
        resolved.relative_to(root_dir)
    except ValueError as err:
        raise GoModError(f"manifest escapes root directory: '{mod_path}'") from err
    if not resolved.is_file():
        raise GoModError(f"manifest is not a regular file: '{mod_path}'")
    return resolved.read_text(encoding="utf-8-sig")


def collect_go_mod_graph_modules(
    go_mod_path: Path,
    require_local_replaces: bool = False,
) -> list[ModuleRef]:
    """Collect remote modules from go_mod_path and main-module local replaces."""
    root_dir = go_mod_path.parent.resolve()
    root_text = _read_confined_go_mod(go_mod_path, root_dir)
    root_requires, main_replaces = parse_go_mod(root_text)

    modules: set[ModuleRef] = set(
        collect_modules_to_verify(root_requires, main_replaces)
    )
    visited: set[Path] = {go_mod_path.resolve()}

    # Go applies only the main module's replace directives, so inspect each
    # local replacement declared by the main module and resolve its requires
    # against main_replaces while ignoring any replace directives inside it.
    for rule in main_replaces:
        if not rule.is_local:
            continue
        candidate_dir = root_dir / rule.new_path
        if candidate_dir.is_symlink():
            raise GoModError(
                f"local replace for {rule.old_path} must not be a symlink: "
                f"'{rule.new_path}'"
            )
        target_dir = candidate_dir.resolve()
        try:
            target_dir.relative_to(root_dir)
        except ValueError as err:
            raise GoModError(
                f"local replace for {rule.old_path} escapes repo root: "
                f"'{rule.new_path}'"
            ) from err
        local_go_mod = target_dir / "go.mod"
        if local_go_mod.is_symlink():
            raise GoModError(
                f"local replace go.mod for {rule.old_path} must not be a symlink: "
                f"'{rule.new_path}'"
            )
        if local_go_mod.is_file():
            resolved_local = local_go_mod.resolve()
            if resolved_local in visited:
                continue
            visited.add(resolved_local)
            local_text = _read_confined_go_mod(local_go_mod, root_dir)
            local_requires, _ = parse_go_mod(local_text)
            modules.update(collect_modules_to_verify(local_requires, main_replaces))
        elif require_local_replaces:
            raise GoModError(
                f"local replace for {rule.old_path} has no go.mod at "
                f"'{rule.new_path}'"
            )

    return sorted(modules)


def _extract_cache_artifact(filename: str) -> tuple[str, str] | None:
    """Return (escaped_version, suffix) for a @v/ cache file, or None for list."""
    if filename in ("list", "list.lock"):
        return None
    for suffix in CACHE_ARTIFACT_SUFFIXES:
        if filename.endswith(suffix):
            version = filename[: -len(suffix)]
            if version:
                return version, suffix
    raise GoModError(f"unexpected file in module cache '@v' directory: '{filename}'")


def collect_cached_modules(cache_dir: Path) -> dict[ModuleRef, CachedModuleFiles]:
    """Collect every module version and its artifacts in a Go download cache."""
    if not cache_dir.is_dir():
        raise GoModError(f"module cache directory does not exist: '{cache_dir}'")
    if cache_dir.is_symlink():
        raise GoModError(f"module cache directory must not be a symlink: '{cache_dir}'")

    collected: dict[ModuleRef, dict[str, Path]] = {}
    modules_with_versions: set[str] = set()
    modules_with_list_only: set[str] = set()

    stack = [cache_dir]
    while stack:
        current = stack.pop()
        for entry in sorted(current.iterdir()):
            rel = entry.relative_to(cache_dir)
            parts = rel.parts
            if entry.is_symlink():
                raise GoModError(f"unexpected symlink in module cache: '{rel}'")
            if entry.is_dir():
                stack.append(entry)
                continue
            # Go caches public checksum-database responses under sumdb/sum.golang.org/.
            if len(parts) >= 2 and parts[0] == "sumdb" and parts[1] == "sum.golang.org":
                continue
            if len(parts) < 3 or parts[-2] != "@v":
                raise GoModError(f"unexpected file in module cache: '{rel}'")
            escaped_mod = "/".join(parts[:-2])
            module_path = unescape_proxy_token(escaped_mod)
            parsed = _extract_cache_artifact(parts[-1])
            if parsed is None:
                modules_with_list_only.add(module_path)
                continue
            escaped_version, suffix = parsed
            version = unescape_proxy_token(escaped_version)
            ref = ModuleRef(path=module_path, version=version)
            modules_with_versions.add(module_path)
            bucket = collected.setdefault(ref, {})
            if suffix in (".mod", ".zip", ".ziphash"):
                bucket[suffix] = entry

    unverified_lists = sorted(modules_with_list_only - modules_with_versions)
    if unverified_lists:
        raise GoModError(
            "module cache contains version list without cached module versions for: "
            + ", ".join(unverified_lists)
        )

    return {
        ref: CachedModuleFiles(
            mod_file=files.get(".mod"),
            zip_file=files.get(".zip"),
            ziphash_file=files.get(".ziphash"),
        )
        for ref, files in sorted(collected.items())
    }


def hash_go_mod_file(path: Path) -> str:
    """Compute Go's dirhash.Hash1 ('h1:...') for a cached .mod file."""
    file_hash = hashlib.sha256(path.read_bytes()).hexdigest()
    summary = f"{file_hash}  go.mod\n".encode("utf-8")
    return "h1:" + base64.b64encode(hashlib.sha256(summary).digest()).decode("ascii")


def hash_zip_file(path: Path) -> str:
    """Compute Go's dirhash.HashZip ('h1:...') for a cached module .zip file."""
    outer = hashlib.sha256()
    with zipfile.ZipFile(path, "r") as archive:
        infos = sorted(archive.infolist(), key=lambda info: info.filename)
        seen: set[str] = set()
        for info in infos:
            if "\n" in info.filename:
                raise GoModError(f"zip entry filename contains newline in '{path}'")
            if info.filename in seen:
                raise GoModError(
                    f"duplicate zip entry '{info.filename}' in '{path}'"
                )
            seen.add(info.filename)
            inner = hashlib.sha256()
            with archive.open(info, "r") as handle:
                while chunk := handle.read(65536):
                    inner.update(chunk)
            outer.update(f"{inner.hexdigest()}  {info.filename}\n".encode("utf-8"))
    return "h1:" + base64.b64encode(outer.digest()).decode("ascii")


def validate_module_ref(ref: ModuleRef) -> str | None:
    """Return an error string if the module path or version is malformed."""
    if not ref.path or ref.path.startswith("/") or ref.path.endswith("/"):
        return "invalid module path"
    segments = ref.path.split("/")
    first = segments[0]
    if "." not in first or first.endswith(".") or not DOMAIN_SEGMENT_RE.fullmatch(first):
        return "invalid module domain"
    for segment in segments:
        if segment in ("", ".", "..") or not PATH_SEGMENT_RE.fullmatch(segment):
            return "invalid module path segment"
    if not VERSION_RE.fullmatch(ref.version) or ".." in ref.version:
        return "invalid module version"
    return None


def _parse_lookup_hashes(body: str, ref: ModuleRef) -> SumdbHashes | None:
    """Parse expected h1: hashes for ref from a sumdb lookup response."""
    lines = body.splitlines()
    if len(lines) < 2 or not lines[0].strip().isdigit():
        return None
    zip_hash: str | None = None
    mod_hash: str | None = None
    for line in lines[1:]:
        if not line.strip():
            break
        parts = line.split()
        if len(parts) != 3 or not parts[2].startswith("h1:"):
            return None
        mod_path, mod_ver, digest = parts
        if mod_path == ref.path and mod_ver == ref.version:
            zip_hash = digest
        elif mod_path == ref.path and mod_ver == f"{ref.version}/go.mod":
            mod_hash = digest
    if zip_hash is None and mod_hash is None:
        return None
    return SumdbHashes(zip_hash=zip_hash, mod_hash=mod_hash)


def lookup_module_hashes(
    ref: ModuleRef,
    sumdb_url: str = DEFAULT_SUMDB_URL,
    timeout: float = DEFAULT_TIMEOUT_SECONDS,
    retries: int = DEFAULT_RETRIES,
    retry_delay: float = DEFAULT_RETRY_DELAY_SECONDS,
    opener: Callable[..., object] = urllib.request.urlopen,
) -> tuple[SumdbHashes | None, str | None]:
    """Fetch public h1: hashes for ref from sumdb_url, or return an error."""
    validation_error = validate_module_ref(ref)
    if validation_error is not None:
        return None, validation_error

    escaped_path = escape_proxy_token(ref.path)
    escaped_version = escape_proxy_token(ref.version)
    base = sumdb_url.rstrip("/")
    host = urllib.parse.urlparse(base).netloc or base
    url = f"{base}/lookup/{escaped_path}@{escaped_version}"
    request = urllib.request.Request(url, headers={"User-Agent": USER_AGENT})

    last_error = "unknown error"
    for attempt in range(1, max(1, retries) + 1):
        try:
            with opener(request, timeout=timeout) as response:
                status = getattr(response, "status", 200)
                body = response.read(4096).decode("utf-8", errors="replace")
            if status != 200:
                return None, f"unexpected HTTP {status} from {host}"
            hashes = _parse_lookup_hashes(body, ref)
            if hashes is None:
                return None, f"unexpected lookup response from {host}"
            return hashes, None
        except urllib.error.HTTPError as err:
            if err.code in (404, 410):
                return None, f"not found in {host} (HTTP {err.code})"
            last_error = f"HTTP {err.code} from {host}"
            if err.code != 429 and err.code < 500:
                return None, last_error
        except (urllib.error.URLError, TimeoutError, OSError) as err:
            last_error = f"request to {host} failed: {err}"

        if attempt < retries and retry_delay > 0:
            time.sleep(retry_delay * attempt)

    return None, last_error


def verify_module(
    ref: ModuleRef,
    sumdb_url: str = DEFAULT_SUMDB_URL,
    timeout: float = DEFAULT_TIMEOUT_SECONDS,
    retries: int = DEFAULT_RETRIES,
    retry_delay: float = DEFAULT_RETRY_DELAY_SECONDS,
    opener: Callable[..., object] = urllib.request.urlopen,
) -> str | None:
    """Return None if ref is in the checksum database, or an error string."""
    _, error = lookup_module_hashes(
        ref,
        sumdb_url=sumdb_url,
        timeout=timeout,
        retries=retries,
        retry_delay=retry_delay,
        opener=opener,
    )
    return error


def _verify_cached_artifacts(
    files: CachedModuleFiles,
    expected: SumdbHashes,
) -> str | None:
    """Compare cached .mod, .zip, and .ziphash files against sumdb h1: hashes."""
    if files.mod_file is not None:
        if expected.mod_hash is None:
            return "checksum database returned no go.mod hash"
        try:
            actual_mod = hash_go_mod_file(files.mod_file)
        except OSError as err:
            return f"failed to read cached .mod: {err}"
        if actual_mod != expected.mod_hash:
            return (
                f"cached .mod hash mismatch (got {actual_mod}, "
                f"expected {expected.mod_hash})"
            )

    if files.ziphash_file is not None:
        if expected.zip_hash is None:
            return "checksum database returned no zip hash"
        try:
            actual_ziphash = files.ziphash_file.read_text(encoding="utf-8").strip()
        except (OSError, UnicodeDecodeError) as err:
            return f"failed to read cached .ziphash: {err}"
        if actual_ziphash != expected.zip_hash:
            return (
                f"cached .ziphash mismatch (got {actual_ziphash}, "
                f"expected {expected.zip_hash})"
            )

    if files.zip_file is not None:
        if expected.zip_hash is None:
            return "checksum database returned no zip hash"
        try:
            actual_zip = hash_zip_file(files.zip_file)
        except (OSError, zipfile.BadZipFile, GoModError) as err:
            return f"failed to hash cached .zip: {err}"
        if actual_zip != expected.zip_hash:
            return (
                f"cached .zip hash mismatch (got {actual_zip}, "
                f"expected {expected.zip_hash})"
            )

    return None


def verify_modules(
    modules: Sequence[ModuleRef],
    sumdb_url: str = DEFAULT_SUMDB_URL,
    timeout: float = DEFAULT_TIMEOUT_SECONDS,
    workers: int = DEFAULT_WORKERS,
    retries: int = DEFAULT_RETRIES,
    retry_delay: float = DEFAULT_RETRY_DELAY_SECONDS,
    opener: Callable[..., object] = urllib.request.urlopen,
) -> tuple[int, list[tuple[ModuleRef, str]]]:
    """Verify all given module refs concurrently against sumdb_url."""
    if not modules:
        return 0, []

    def check(ref: ModuleRef) -> tuple[ModuleRef, str | None]:
        return ref, verify_module(
            ref,
            sumdb_url=sumdb_url,
            timeout=timeout,
            retries=retries,
            retry_delay=retry_delay,
            opener=opener,
        )

    worker_count = max(1, min(workers, len(modules)))
    with ThreadPoolExecutor(max_workers=worker_count) as executor:
        results = list(executor.map(check, modules))

    failures = [(ref, err) for ref, err in results if err is not None]
    return len(modules), failures


def verify_go_mod(
    go_mod_path: Path,
    sumdb_url: str = DEFAULT_SUMDB_URL,
    timeout: float = DEFAULT_TIMEOUT_SECONDS,
    workers: int = DEFAULT_WORKERS,
    retries: int = DEFAULT_RETRIES,
    retry_delay: float = DEFAULT_RETRY_DELAY_SECONDS,
    require_local_replaces: bool = False,
    opener: Callable[..., object] = urllib.request.urlopen,
) -> tuple[int, list[tuple[ModuleRef, str]]]:
    """Parse go_mod_path and verify all required remote modules against sumdb_url."""
    modules = collect_go_mod_graph_modules(
        go_mod_path, require_local_replaces=require_local_replaces
    )
    return verify_modules(
        modules,
        sumdb_url=sumdb_url,
        timeout=timeout,
        workers=workers,
        retries=retries,
        retry_delay=retry_delay,
        opener=opener,
    )


def verify_cache_dir(
    cache_dir: Path,
    sumdb_url: str = DEFAULT_SUMDB_URL,
    timeout: float = DEFAULT_TIMEOUT_SECONDS,
    workers: int = DEFAULT_WORKERS,
    retries: int = DEFAULT_RETRIES,
    retry_delay: float = DEFAULT_RETRY_DELAY_SECONDS,
    opener: Callable[..., object] = urllib.request.urlopen,
) -> tuple[int, list[tuple[ModuleRef, str]]]:
    """Verify every cached module and its content hashes against sumdb_url."""
    cached = collect_cached_modules(cache_dir)
    if not cached:
        return 0, []

    def check(
        item: tuple[ModuleRef, CachedModuleFiles],
    ) -> tuple[ModuleRef, str | None]:
        ref, files = item
        hashes, error = lookup_module_hashes(
            ref,
            sumdb_url=sumdb_url,
            timeout=timeout,
            retries=retries,
            retry_delay=retry_delay,
            opener=opener,
        )
        if error is not None or hashes is None:
            return ref, error or "missing checksum database hashes"
        return ref, _verify_cached_artifacts(files, hashes)

    items = list(cached.items())
    worker_count = max(1, min(workers, len(items)))
    with ThreadPoolExecutor(max_workers=worker_count) as executor:
        results = list(executor.map(check, items))

    failures = [(ref, err) for ref, err in results if err is not None]
    return len(items), failures


def main(argv: Sequence[str] | None = None) -> int:
    parser = argparse.ArgumentParser(
        description=(
            "Fail if any remote module in go.mod or a Go download cache is not "
            "logged in the public Go checksum database."
        )
    )
    parser.add_argument(
        "go_mod",
        nargs="?",
        default=None,
        help="Path to the go.mod file to check (default: go.mod).",
    )
    parser.add_argument(
        "--cache-dir",
        default=None,
        help="Path to a Go module download cache (GOMODCACHE/cache/download) to audit.",
    )
    parser.add_argument(
        "--require-local-replaces",
        action="store_true",
        help="Fail if a local replace target directory has no go.mod file.",
    )
    parser.add_argument(
        "--sumdb-url",
        default=DEFAULT_SUMDB_URL,
        help=f"Go checksum database base URL (default: {DEFAULT_SUMDB_URL}).",
    )
    parser.add_argument(
        "--timeout",
        type=float,
        default=DEFAULT_TIMEOUT_SECONDS,
        help="Per-request HTTP timeout in seconds.",
    )
    parser.add_argument(
        "--workers",
        type=int,
        default=DEFAULT_WORKERS,
        help="Maximum concurrent lookup requests.",
    )
    args = parser.parse_args(argv)
    if args.timeout <= 0:
        parser.error("--timeout must be positive")
    if args.workers < 1:
        parser.error("--workers must be at least 1")
    if args.cache_dir is not None and args.go_mod is not None:
        parser.error("pass either a go.mod path or --cache-dir, not both")

    target_path = Path(
        args.cache_dir if args.cache_dir is not None else (args.go_mod or "go.mod")
    )
    try:
        if args.cache_dir is not None:
            checked_count, failures = verify_cache_dir(
                target_path,
                sumdb_url=args.sumdb_url,
                timeout=args.timeout,
                workers=args.workers,
            )
        else:
            checked_count, failures = verify_go_mod(
                target_path,
                sumdb_url=args.sumdb_url,
                timeout=args.timeout,
                workers=args.workers,
                require_local_replaces=args.require_local_replaces,
            )
    except (OSError, UnicodeDecodeError, GoModError) as err:
        print(f"Error reading {target_path}: {err}", file=sys.stderr)
        return 1

    if failures:
        print(
            f"Found {len(failures)} module(s) in {target_path} that could not be "
            f"verified as public:",
            file=sys.stderr,
        )
        for ref, reason in failures:
            print(f"  {ref.path} {ref.version}: {reason}", file=sys.stderr)
        return 1

    print(f"Verified {checked_count} public Go module(s) in {target_path}.")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
