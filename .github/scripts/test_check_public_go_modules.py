"""Unit tests for public Go module verification, without network access."""

from contextlib import redirect_stderr, redirect_stdout
from io import BytesIO, StringIO
from pathlib import Path
import tempfile
import unittest
import urllib.error
import urllib.request
import zipfile

import check_public_go_modules as checker


class _FakeResponse:
    def __init__(self, body: str, status: int = 200) -> None:
        self.status = status
        self._body = body.encode("utf-8")

    def read(self, size: int = -1) -> bytes:
        return self._body if size < 0 else self._body[:size]

    def __enter__(self) -> "_FakeResponse":
        return self

    def __exit__(self, *_args: object) -> None:
        return None


def _lookup_body(
    module_path: str,
    version: str,
    zip_hash: str = "h1:fakehash=",
    mod_hash: str = "h1:fakemodhash=",
) -> str:
    return (
        "12345\n"
        f"{module_path} {version} {zip_hash}\n"
        f"{module_path} {version}/go.mod {mod_hash}\n"
    )


class CheckPublicGoModulesTest(unittest.TestCase):
    def setUp(self) -> None:
        directory = tempfile.TemporaryDirectory(prefix="check-go-modules-")
        self.addCleanup(directory.cleanup)
        self.directory = Path(directory.name)

    def _write_file(self, rel_path: str, content: str) -> Path:
        path = self.directory / rel_path
        path.parent.mkdir(parents=True, exist_ok=True)
        path.write_text(content, encoding="utf-8")
        return path

    def _write_zip(self, rel_path: str, entries: dict[str, bytes]) -> Path:
        path = self.directory / rel_path
        path.parent.mkdir(parents=True, exist_ok=True)
        with zipfile.ZipFile(path, "w") as archive:
            for name, data in entries.items():
                archive.writestr(name, data)
        return path

    def test_escape_and_unescape_proxy_token(self) -> None:
        cases = [
            ("github.com/BurntSushi/toml", "github.com/!burnt!sushi/toml"),
            ("v1.0.0-RC1+incompatible", "v1.0.0-!r!c1+incompatible"),
            ("golang.org/x/mod", "golang.org/x/mod"),
        ]
        for raw, escaped in cases:
            with self.subTest(raw=raw):
                self.assertEqual(checker.escape_proxy_token(raw), escaped)
                self.assertEqual(checker.unescape_proxy_token(escaped), raw)

    def test_unescape_proxy_token_rejects_malformed_tokens(self) -> None:
        cases = [
            "github.com/trailing!",
            "github.com/!Bad/mod",
            "github.com/!1bad/mod",
            "github.com/Upper/mod",
        ]
        for token in cases:
            with self.subTest(token=token):
                with self.assertRaises(checker.GoModError):
                    checker.unescape_proxy_token(token)

    def test_parse_and_collect_handles_require_replace_comments_and_quotes(self) -> None:
        go_mod = r"""
        module github.com/databricks/terraform-provider-databricks

        go 1.26.10

        require "github.com/\x67oogle/go-cmp" v0.7.0 // direct

        require (
            github.com/databricks/databricks-sdk-go v0.0.0-00010101000000-000000000000
            "github.com/BurntSushi/\164oml" v1.4.1 // indirect
            github.com/old/mod v1.0.0
            github.com/old/mod v2.0.0
        )

        exclude github.com/ignored/mod v0.1.0

        tool (
            golang.org/x/tools/cmd/goimports
        )

        replace (
            github.com/databricks/databricks-sdk-go => ./databricks-sdk-go
            github.com/old/mod v1.0.0 => github.com/new/mod v1.1.0
            github.com/transitive/dep => databricks.com/internal/secret v0.1.0
        )
        """
        requires, replaces = checker.parse_go_mod(go_mod)
        self.assertEqual(
            checker.collect_modules_to_verify(requires, replaces),
            [
                checker.ModuleRef("databricks.com/internal/secret", "v0.1.0"),
                checker.ModuleRef("github.com/BurntSushi/toml", "v1.4.1"),
                checker.ModuleRef("github.com/google/go-cmp", "v0.7.0"),
                checker.ModuleRef("github.com/new/mod", "v1.1.0"),
                checker.ModuleRef("github.com/old/mod", "v2.0.0"),
            ],
        )

    def test_collect_go_mod_graph_includes_local_replace_dependencies(self) -> None:
        root_mod = self._write_file(
            "repo/go.mod",
            """
            module github.com/databricks/terraform-provider-databricks
            go 1.26.10
            require (
                github.com/databricks/databricks-sdk-go v0.0.0-00010101000000-000000000000
                github.com/google/go-cmp v0.7.0
            )
            replace github.com/databricks/databricks-sdk-go => ./databricks-sdk-go
            """,
        )
        # Child-module replace directives are ignored by Go and must not fail
        # verification even if they reference a missing local path or private module.
        self._write_file(
            "repo/databricks-sdk-go/go.mod",
            """
            module github.com/databricks/databricks-sdk-go
            go 1.25.0
            require (
                github.com/google/go-cmp v0.7.0
                databricks.com/internal/sdk-only v0.2.0
            )
            replace (
                github.com/unused/local => ./not-shipped
                github.com/unused/remote => databricks.com/internal/ignored v0.1.0
            )
            """,
        )
        self.assertEqual(
            checker.collect_go_mod_graph_modules(root_mod, require_local_replaces=True),
            [
                checker.ModuleRef("databricks.com/internal/sdk-only", "v0.2.0"),
                checker.ModuleRef("github.com/google/go-cmp", "v0.7.0"),
            ],
        )

    def test_collect_go_mod_graph_local_replace_missing_or_escaping(self) -> None:
        missing_mod = self._write_file(
            "missing/go.mod",
            """
            module example.com/missing
            go 1.26.0
            require github.com/foo/bar v0.0.0
            replace github.com/foo/bar => ./absent
            """,
        )
        self.assertEqual(
            checker.collect_go_mod_graph_modules(
                missing_mod, require_local_replaces=False
            ),
            [],
        )
        with self.assertRaises(checker.GoModError):
            checker.collect_go_mod_graph_modules(missing_mod, require_local_replaces=True)

        outside = self.directory / "outside"
        outside.mkdir()
        secret_file = outside / "secret"
        secret_file.write_text("TOP_SECRET_TOKEN\n", encoding="utf-8")
        (outside / "go.mod").write_text("module example.com/out\n", encoding="utf-8")

        symlink_root_dir = self.directory / "symlink-root"
        symlink_root_dir.mkdir()
        symlink_root_mod = symlink_root_dir / "go.mod"
        symlink_root_mod.symlink_to(secret_file)
        with self.assertRaises(checker.GoModError) as ctx:
            checker.collect_go_mod_graph_modules(symlink_root_mod)
        self.assertNotIn("TOP_SECRET_TOKEN", str(ctx.exception))

        symlink_mod = self._write_file(
            "symlink/go.mod",
            """
            module example.com/symlink
            go 1.26.0
            require github.com/foo/bar v0.0.0
            replace github.com/foo/bar => ./link
            """,
        )
        (symlink_mod.parent / "link").symlink_to(outside)
        with self.assertRaises(checker.GoModError):
            checker.collect_go_mod_graph_modules(symlink_mod, require_local_replaces=True)

        local_symlink_mod = self._write_file(
            "local-symlink/go.mod",
            """
            module example.com/local-symlink
            go 1.26.0
            require github.com/foo/bar v0.0.0
            replace github.com/foo/bar => ./child
            """,
        )
        child_dir = local_symlink_mod.parent / "child"
        child_dir.mkdir()
        (child_dir / "go.mod").symlink_to(secret_file)
        with self.assertRaises(checker.GoModError) as ctx:
            checker.collect_go_mod_graph_modules(
                local_symlink_mod, require_local_replaces=True
            )
        self.assertNotIn("TOP_SECRET_TOKEN", str(ctx.exception))

    def test_rejects_unsafe_local_replaces(self) -> None:
        for bad_target in ("/etc/passwd", "../outside", "./a/../../outside", ".\\win"):
            with self.subTest(bad_target=bad_target):
                go_mod = f"""
                module example.com/test
                go 1.26.0
                require github.com/foo/bar v1.0.0
                replace github.com/foo/bar => {bad_target}
                """
                requires, replaces = checker.parse_go_mod(go_mod)
                with self.assertRaises(checker.GoModError):
                    checker.collect_modules_to_verify(requires, replaces)

    def test_rejects_malformed_go_mod(self) -> None:
        cases = [
            "module example.com/test\nunknown_directive foo\n",
            "module example.com/test\nrequire (\n  github.com/foo/bar v1.0.0\n",
            "module example.com/test\nrequire github.com/foo/bar\n",
            "module example.com/test\nreplace github.com/foo/bar v1.0.0\n",
            'module example.com/test\nrequire "unterminated v1.0.0\n',
            r'module example.com/test\nrequire "bad\xZZ" v1.0.0\n',
        ]
        for content in cases:
            with self.subTest(content=content):
                with self.assertRaises(checker.GoModError):
                    checker.parse_go_mod(content)

    def test_validate_module_ref(self) -> None:
        cases = [
            (checker.ModuleRef("github.com/foo/../bar", "v1.0.0"), "invalid module path segment"),
            (checker.ModuleRef("github.com/foo/bar?x=1", "v1.0.0"), "invalid module path segment"),
            (checker.ModuleRef("github.com/foo/bar#frag", "v1.0.0"), "invalid module path segment"),
            (checker.ModuleRef("nodomain/bar", "v1.0.0"), "invalid module domain"),
            (checker.ModuleRef("Example.com/foo/bar", "v1.0.0"), "invalid module domain"),
            (checker.ModuleRef("github.com/foo/bar", "1.0.0"), "invalid module version"),
            (checker.ModuleRef("github.com/foo/bar", "v1.0.0/../v2"), "invalid module version"),
        ]
        for ref, want in cases:
            with self.subTest(ref=ref):
                self.assertEqual(checker.validate_module_ref(ref), want)

    def test_verify_go_mod_cases(self) -> None:
        known = {
            "https://sum.golang.org/lookup/github.com/!burnt!sushi/toml@v1.4.1": (
                _lookup_body("github.com/BurntSushi/toml", "v1.4.1")
            ),
            "https://sum.golang.org/lookup/github.com/google/go-cmp@v0.7.0": (
                _lookup_body("github.com/google/go-cmp", "v0.7.0")
            ),
        }

        def fake_opener(request: urllib.request.Request, timeout: float = 0) -> object:
            del timeout
            if request.full_url in known:
                return _FakeResponse(known[request.full_url])
            raise urllib.error.HTTPError(
                request.full_url, 404, "Not Found", {}, BytesIO(b"not found")
            )

        cases = [
            (
                "public-only",
                """
                module example.com/public
                go 1.26.0
                require (
                    github.com/BurntSushi/toml v1.4.1
                    github.com/google/go-cmp v0.7.0
                )
                """,
                (2, []),
            ),
            (
                "with-internal",
                """
                module example.com/with-internal
                go 1.26.0
                require (
                    github.com/google/go-cmp v0.7.0
                    databricks.com/internal/example v1.0.0
                )
                """,
                (
                    2,
                    [
                        (
                            checker.ModuleRef("databricks.com/internal/example", "v1.0.0"),
                            "not found in sum.golang.org (HTTP 404)",
                        )
                    ],
                ),
            ),
        ]
        for name, content, want in cases:
            with self.subTest(name=name):
                go_mod = self._write_file(f"{name}/go.mod", content)
                got = checker.verify_go_mod(go_mod, opener=fake_opener, retry_delay=0)
                self.assertEqual(got, want)

    def test_verify_cache_dir_cases(self) -> None:
        toml_mod = self._write_file(
            "fixtures/toml.mod", "module github.com/BurntSushi/toml\n"
        )
        toml_zip = self._write_zip(
            "fixtures/toml.zip",
            {
                "github.com/BurntSushi/toml@v1.4.1/go.mod": b"module github.com/BurntSushi/toml\n",
                "github.com/BurntSushi/toml@v1.4.1/decode.go": b"package toml\n",
            },
        )
        toml_mod_hash = checker.hash_go_mod_file(toml_mod)
        toml_zip_hash = checker.hash_zip_file(toml_zip)

        cmp_mod = self._write_file("fixtures/cmp.mod", "module github.com/google/go-cmp\n")
        cmp_mod_hash = checker.hash_go_mod_file(cmp_mod)

        tampered_mod = self._write_file(
            "fixtures/tampered.mod", "module github.com/google/go-cmp\n// internal override\n"
        )
        tampered_mod_hash = checker.hash_go_mod_file(tampered_mod)
        tampered_zip = self._write_zip(
            "fixtures/tampered.zip",
            {
                "github.com/BurntSushi/toml@v1.4.1/decode.go": b"package toml // private\n",
            },
        )
        tampered_zip_hash = checker.hash_zip_file(tampered_zip)

        known = {
            "https://sum.golang.org/lookup/github.com/!burnt!sushi/toml@v1.4.1": (
                _lookup_body(
                    "github.com/BurntSushi/toml",
                    "v1.4.1",
                    zip_hash=toml_zip_hash,
                    mod_hash=toml_mod_hash,
                )
            ),
            "https://sum.golang.org/lookup/github.com/google/go-cmp@v0.7.0": (
                _lookup_body(
                    "github.com/google/go-cmp",
                    "v0.7.0",
                    zip_hash="h1:cmpziphash=",
                    mod_hash=cmp_mod_hash,
                )
            ),
        }

        def fake_opener(request: urllib.request.Request, timeout: float = 0) -> object:
            del timeout
            if request.full_url in known:
                return _FakeResponse(known[request.full_url])
            raise urllib.error.HTTPError(
                request.full_url, 404, "Not Found", {}, BytesIO(b"not found")
            )

        cases = [
            (
                "public-cache-matching-hashes",
                {
                    "github.com/!burnt!sushi/toml/@v/v1.4.1.mod": toml_mod.read_bytes(),
                    "github.com/!burnt!sushi/toml/@v/v1.4.1.zip": toml_zip.read_bytes(),
                    "github.com/!burnt!sushi/toml/@v/v1.4.1.ziphash": toml_zip_hash.encode("utf-8"),
                    "github.com/!burnt!sushi/toml/@v/list": b"v1.4.1\n",
                    "github.com/google/go-cmp/@v/v0.7.0.info": b"{}",
                    "github.com/google/go-cmp/@v/v0.7.0.lock": b"",
                    "github.com/google/go-cmp/@v/v0.7.0.mod": cmp_mod.read_bytes(),
                    "sumdb/sum.golang.org/lookup/github.com/google/go-cmp@v0.7.0": b"ok",
                },
                (2, []),
            ),
            (
                "transitive-internal-mod",
                {
                    "github.com/google/go-cmp/@v/v0.7.0.mod": cmp_mod.read_bytes(),
                    "databricks.com/internal/transitive/@v/v0.1.0.mod": b"module internal\n",
                },
                (
                    2,
                    [
                        (
                            checker.ModuleRef("databricks.com/internal/transitive", "v0.1.0"),
                            "not found in sum.golang.org (HTTP 404)",
                        )
                    ],
                ),
            ),
            (
                "tampered-mod-content",
                {
                    "github.com/google/go-cmp/@v/v0.7.0.mod": tampered_mod.read_bytes(),
                },
                (
                    1,
                    [
                        (
                            checker.ModuleRef("github.com/google/go-cmp", "v0.7.0"),
                            f"cached .mod hash mismatch (got {tampered_mod_hash}, "
                            f"expected {cmp_mod_hash})",
                        )
                    ],
                ),
            ),
            (
                "tampered-zip-content",
                {
                    "github.com/!burnt!sushi/toml/@v/v1.4.1.zip": tampered_zip.read_bytes(),
                },
                (
                    1,
                    [
                        (
                            checker.ModuleRef("github.com/BurntSushi/toml", "v1.4.1"),
                            f"cached .zip hash mismatch (got {tampered_zip_hash}, "
                            f"expected {toml_zip_hash})",
                        )
                    ],
                ),
            ),
            (
                "tampered-ziphash-file",
                {
                    "github.com/!burnt!sushi/toml/@v/v1.4.1.ziphash": b"h1:wrong=\n",
                },
                (
                    1,
                    [
                        (
                            checker.ModuleRef("github.com/BurntSushi/toml", "v1.4.1"),
                            f"cached .ziphash mismatch (got h1:wrong=, "
                            f"expected {toml_zip_hash})",
                        )
                    ],
                ),
            ),
        ]
        for name, files, want in cases:
            with self.subTest(name=name):
                cache_root = self.directory / name
                for rel, data in files.items():
                    target = cache_root / rel
                    target.parent.mkdir(parents=True, exist_ok=True)
                    target.write_bytes(data)
                got = checker.verify_cache_dir(
                    cache_root, opener=fake_opener, retry_delay=0
                )
                self.assertEqual(got, want)

    def test_collect_cached_modules_rejects_unexpected_entries(self) -> None:
        cases = [
            ("stray-file", ["stray.txt"]),
            ("foreign-sumdb", ["sumdb/internal.example/lookup/foo"]),
            ("unknown-suffix", ["github.com/google/go-cmp/@v/v0.7.0.tar"]),
            ("list-without-version", ["databricks.com/internal/onlylist/@v/list"]),
        ]
        for name, files in cases:
            with self.subTest(name=name):
                cache_root = self.directory / name
                for rel in files:
                    self._write_file(f"{name}/{rel}", "data")
                with self.assertRaises(checker.GoModError):
                    checker.collect_cached_modules(cache_root)

        symlink_cache = self.directory / "symlink-cache"
        self._write_file("symlink-cache/github.com/google/go-cmp/@v/v0.7.0.mod", "data")
        (symlink_cache / "escape").symlink_to(self.directory)
        with self.assertRaises(checker.GoModError):
            checker.collect_cached_modules(symlink_cache)

    def test_verify_module_rejects_unexpected_200_body(self) -> None:
        def html_opener(request: urllib.request.Request, timeout: float = 0) -> object:
            del request, timeout
            return _FakeResponse("<html>not a sumdb record</html>", status=200)

        self.assertEqual(
            checker.verify_module(
                checker.ModuleRef("github.com/google/go-cmp", "v0.7.0"),
                opener=html_opener,
                retry_delay=0,
            ),
            "unexpected lookup response from sum.golang.org",
        )

    def test_verify_module_retries_transient_5xx_then_succeeds(self) -> None:
        attempts = 0
        ref = checker.ModuleRef("github.com/google/go-cmp", "v0.7.0")

        def flaky_opener(request: urllib.request.Request, timeout: float = 0) -> object:
            nonlocal attempts
            del timeout
            attempts += 1
            if attempts < 3:
                raise urllib.error.HTTPError(
                    request.full_url, 503, "Service Unavailable", {}, BytesIO(b"busy")
                )
            return _FakeResponse(_lookup_body(ref.path, ref.version))

        self.assertEqual(
            (
                checker.verify_module(ref, opener=flaky_opener, retries=3, retry_delay=0),
                attempts,
            ),
            (None, 3),
        )

    def test_cli_reports_parse_error_with_exit_1(self) -> None:
        bad_mod = self._write_file("bad/go.mod", "module example.com/bad\nbogus_directive x\n")
        stdout, stderr = StringIO(), StringIO()
        with redirect_stdout(stdout), redirect_stderr(stderr):
            code = checker.main([str(bad_mod)])
        self.assertEqual(
            (code, stdout.getvalue(), stderr.getvalue()),
            (
                1,
                "",
                f"Error reading {bad_mod}: line 2: unknown directive 'bogus_directive'\n",
            ),
        )


if __name__ == "__main__":
    unittest.main()
