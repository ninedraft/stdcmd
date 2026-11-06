# stdcmd — CLI Specifications (MVP)

Status: **Agreed design draft**  
Last updated: **2026-11-06**

## 1. Purpose and scope

`stdcmd` is a collection of small, independent, cross-platform command-line programs that expose selected functionality from the Go standard library. Their primary use is in Makefiles, `go generate`, build pipelines, and other automation for Go projects.

The commands should remain thin wrappers. They are **not** intended to match the complete functionality of Unix tools with similar names.

The MVP includes:

| Command | Standard-library package | Role |
| --- | --- | --- |
| `tar` | `archive/tar` | Create TAR archives from directories |
| `gzip` | `compress/gzip` | Compress/decompress a byte stream |
| `zlib` | `compress/zlib` | Compress/decompress a byte stream |
| `flate` | `compress/flate` | Compress/decompress a raw DEFLATE byte stream |
| `zip` | `archive/zip` | Create ZIP archives from directories |
| `base64` | `encoding/base64` | Encode/decode a byte stream |
| `hex` | `encoding/hex` | Encode/decode a byte stream |
| `sha256` | `crypto/sha256` | Calculate a SHA-256 digest |
| `sha512` | `crypto/sha512` | Calculate SHA-512-family digests |
| `url` | `net/url` | Escape, unescape, and inspect URL components |
| `ip` | `net/netip` | Manipulate IP addresses and prefixes |
| `uuid` | `uuid` | Generate and validate UUIDs |

Each command is a separate `package main` suitable for adding as a module tool dependency with `go get -tool` and invoking using `go tool <name>` (Go 1.24+).

## 2. Common CLI contract

### 2.1 Argument parsing

- Use the Go standard-library **`flag` package**. Do not introduce a third-party or custom flag parser.
- **All flags must precede positional arguments**. For commands with subcommands, parse the subcommand's flags after its name and before its positional arguments.
- Do not attempt GNU-style flag interspersing or automatic argument permutation.
- Reject unknown flags, missing required arguments, and extra positional arguments.
- Provide `-h` / `-help` usage through the standard `flag` behavior. Usage goes to stderr by default; an explicit help request exits successfully.

### 2.2 Standard stream flags

Commands that consume exactly one input byte stream provide:

```text
-in <file>    Input file; "-" means stdin. Default: "-".
```

Commands that produce substantial binary output as a file/artifact (`tar`, `gzip`, `zlib`, `flate`, and `zip`) also provide:

```text
-out <file>   Output file; "-" means stdout. Default: "-".
```

The `base64`, `hex`, `sha256`, and `sha512` commands **do not** provide `-out`; they always write to stdout. The `url` and `ip` commands accept scalar positional arguments and provide neither `-in` nor `-out`.

Relative paths are interpreted relative to the process's current working directory. Commands do not automatically create parent directories, change file extensions, delete source files, or print progress messages.

### 2.3 Output and exit status

- Exit `0`: successful operation, including a valid `false` result from an IP predicate.
- Exit `1`: any invalid argument, I/O failure, malformed input, or processing failure.
- Diagnostics go **only to stderr**. Successful commands are silent on stderr.
- Stdout contains **only the requested result**, never labels, filenames, progress, or logs.
- Byte-stream transformations (`gzip`, `zlib`, `base64`, `hex`) and URL string operations do **not** append a newline to their output.
- Hash digests and `ip` results end with exactly one newline.
- An output sent to stdout may already be partially written when a late error is detected; a nonzero exit code must still be returned.
- For `-out <file>`, stage the output in a temporary file in the destination directory and publish it only after the operation, checksum verification (where applicable), flushing, and closing succeed. Remove the temporary file after failure. Document platform-specific replacement/rename limitations in the implementation.
- Reject an input path that resolves to the same file as a file output path.

### 2.4 Implementation constraints

- Depend only on Go standard-library packages.
- Process byte streams incrementally using `io.Reader` / `io.Writer`; do not use `io.ReadAll` for potentially unbounded inputs.
- Handle `Close`, flush, and copy errors explicitly, including errors returned only when closing a compressor or archive writer.
- Preserve binary data without implicit character-set conversions or newline normalization.
- Prefer deterministic output and behavior appropriate for automated builds.

## 3. `tar` — `archive/tar`

**Purpose:** Create a TAR archive from a directory. Extraction and listing are intentionally out of scope.

```text
tar [-out file] [-mtime seconds] <directory>
```

| Flag | Default | Meaning |
| --- | --- | --- |
| `-out` | `-` | TAR output file, or stdout |
| `-mtime` | `0` | Unix timestamp (seconds) to record for all archive entries |

**Behavior**

1. Require exactly one positional argument naming an existing directory.
2. Archive the **contents** of that directory, not the directory itself. For `./dist/a.txt`, store `a.txt`.
3. Recursively include regular files, directories (including empty directories), and symbolic links. Preserve symbolic links as links; do not follow them.
4. Reject unsupported file types (sockets, devices, FIFOs, etc.) instead of silently skipping them.
5. Use relative archive paths with `/` separators and lexical ordering of entries, independent of filesystem enumeration order.
6. Normalize UID and GID to `0`, clear user and group names, and set each entry's modification time from `-mtime` (default Unix epoch). Do not record access/change times or host-dependent extended metadata.
7. Retain file permission bits, including executable bits. Because source permission bits may differ across operating systems, byte-for-byte identity **across OSes is not guaranteed** without additional verification.
8. Given the same input tree (including contents, types, paths, modes, and link targets), `-mtime`, and Go toolchain implementation, produce byte-identical TAR output.
9. Reject an `-out` path located inside the input directory to prevent including the archive in itself.

**Examples**

```sh
go tool tar -out dist.tar ./dist
go tool tar ./dist > dist.tar
go tool tar -mtime 1700000000 ./dist > dist.tar
```

**Out of scope:** extraction, archive listing, compression, include/exclude filters, incremental archives, special filesystem objects, preservation of ownership.

## 4. `gzip` — `compress/gzip`

**Purpose:** Compress or decompress one byte stream in GZIP format.

```text
gzip [-in file] [-out file] [-d] [-level n]
```

| Flag | Default | Meaning |
| --- | --- | --- |
| `-in` | `-` | Input stream |
| `-out` | `-` | Output stream |
| `-d` | `false` | Decompress instead of compress |
| `-level` | `-1` | Compression level: `-1` (default), or `0` through `9` |

**Behavior**

- Compress by default; decompress when `-d` is set.
- Use `gzip.NewWriterLevel` for compression and `gzip.NewReader` for decompression.
- On compression, write no source filename or comment, use a zero modification time, and set the GZIP OS field to the unknown/generic value (`255`) for consistent metadata.
- On decompression, consume concatenated GZIP members according to the standard reader's multistream behavior and verify checksums by reading through EOF.
- `-level` is compression-only; reject an explicitly provided `-level` together with `-d`.
- Preserve bytes exactly after a successful compress/decompress round trip.

**Examples**

```sh
go tool gzip -in dist.tar -out dist.tar.gz
go tool gzip -level 9 < dist.tar > dist.tar.gz
go tool gzip -d -in dist.tar.gz -out dist.tar
```

**Out of scope:** directory traversal, filename inference, source deletion, header display, custom GZIP metadata.

## 5. `zlib` — `compress/zlib`

**Purpose:** Compress or decompress one byte stream in ZLIB format.

```text
zlib [-in file] [-out file] [-d] [-level n]
```

| Flag | Default | Meaning |
| --- | --- | --- |
| `-in` | `-` | Input stream |
| `-out` | `-` | Output stream |
| `-d` | `false` | Decompress instead of compress |
| `-level` | `-1` | Compression level: `-1` (default), or `0` through `9` |

**Behavior**

- Match `gzip`'s stream, flag, error, and output conventions, but use `compress/zlib`.
- Validate ZLIB framing and checksums on decompression.
- Reject an explicitly provided `-level` with `-d`.
- Do not auto-detect GZIP or raw DEFLATE input.

**Examples**

```sh
go tool zlib -in data.bin -out data.zlib
go tool zlib -d < data.zlib > data.bin
```

**Out of scope:** preset/custom dictionaries, raw DEFLATE, automatic format detection, file/directory management.

## 6. `base64` — `encoding/base64`

**Purpose:** Encode or decode a single byte stream using RFC 4648 Base64.

```text
base64 [-in file] [-d] [-url] [-raw]
```

| Flag | Default | Meaning |
| --- | --- | --- |
| `-in` | `-` | Input stream |
| `-d` | `false` | Decode instead of encode |
| `-url` | `false` | Use the URL-safe alphabet |
| `-raw` | `false` | Use unpadded encoding |

**Behavior**

- Default to padded standard Base64; select the corresponding standard/raw/URL/raw-URL encoding based on flags.
- Apply the same alphabet and padding selection when decoding.
- Always write to stdout without a trailing newline or automatic line wrapping.
- Decode using the standard library's rules (including its treatment of CR/LF); reject other malformed input.
- Process arbitrarily large inputs incrementally.

**Examples**

```sh
go tool base64 -in data.bin
go tool base64 -url -raw -in data.bin
printf 'hello' | go tool base64
printf 'aGVsbG8=' | go tool base64 -d
```

**Out of scope:** output files, custom alphabets, configurable wrapping, permissive decoding of arbitrary invalid characters.

## 7. `hex` — `encoding/hex`

**Purpose:** Encode or decode a single byte stream as hexadecimal characters.

```text
hex [-in file] [-d]
```

| Flag | Default | Meaning |
| --- | --- | --- |
| `-in` | `-` | Input stream |
| `-d` | `false` | Decode instead of encode |

**Behavior**

- Encode as continuous lowercase hexadecimal (`0-9a-f`), without spaces, prefixes, or a trailing newline.
- Decode uppercase and lowercase hexadecimal strictly; reject whitespace, invalid digits, and an odd number of digits.
- Always write to stdout and process data incrementally.

**Examples**

```sh
printf 'hello' | go tool hex          # 68656c6c6f
printf '68656c6c6f' | go tool hex -d
```

**Out of scope:** output files, hexdump formatting, offsets, ASCII columns, separators.

## 8. `sha256` — `crypto/sha256`

**Purpose:** Calculate the SHA-256 digest of one byte stream.

```text
sha256 [-in file]
```

| Flag | Default | Meaning |
| --- | --- | --- |
| `-in` | `-` | Input stream |

**Behavior**

- Hash all input bytes incrementally with SHA-256.
- Write exactly 64 lowercase hexadecimal characters followed by one `\n` to stdout.
- Do not print a filename, prefix, or label.

**Examples**

```sh
go tool sha256 -in dist.tar.gz
go tool sha256 < dist.tar.gz
```

**Out of scope:** verification mode, checksum-list files, multiple inputs, directory hashing, other algorithms.

## 9. `sha512` — `crypto/sha512`

**Purpose:** Calculate a SHA-512-family digest of one byte stream.

```text
sha512 [-in file] [-variant name]
```

| Flag | Default | Meaning |
| --- | --- | --- |
| `-in` | `-` | Input stream |
| `-variant` | `512` | One of `512`, `384`, `512/256`, `512/224` |

**Behavior**

- Use the corresponding SHA-512, SHA-384, SHA-512/256, or SHA-512/224 implementation from `crypto/sha512`.
- Write a lowercase hexadecimal digest followed by one `\n`; its length depends on the selected variant.
- Follow `sha256`'s input, stdout, and error conventions.

**Examples**

```sh
go tool sha512 -in data.bin
go tool sha512 -variant 384 -in data.bin
go tool sha512 -variant 512/256 < data.bin
```

**Out of scope:** verification mode, checksum-list files, multiple inputs, directory hashing, other hash families.

## 10. `url` — `net/url`

**Purpose:** Escape, unescape, and extract components of URL strings.

```text
url <command> [arguments]
```

| Subcommand | Arguments | Operation |
| --- | --- | --- |
| `query-escape` | `<string>` | `url.QueryEscape` |
| `query-unescape` | `<string>` | `url.QueryUnescape` |
| `path-escape` | `<string>` | `url.PathEscape` |
| `path-unescape` | `<string>` | `url.PathUnescape` |
| `get` | `<field> <url>` | Parse URL and extract one component |

The `get` fields are: `scheme`, `host`, `hostname`, `port`, `path`, `raw-query`, and `fragment`.

**Behavior**

- Use positional strings only; no `-in` or `-out`.
- Require the exact number of arguments specified for each subcommand.
- Write only the resulting string to stdout, **without** an appended newline; output may contain arbitrary decoded characters.
- Query unescaping interprets `+` as a space; path unescaping does not.
- `get path` returns decoded `URL.Path`, while `get raw-query` returns the raw query text without `?`.
- A missing but valid URL component yields an empty string, not an error.
- Malformed percent escapes or URL syntax errors produce a nonzero exit code.

**Examples**

```sh
go tool url query-escape 'hello world'             # hello+world
go tool url path-escape 'hello world'              # hello%20world
go tool url query-unescape 'hello+world'           # hello world
go tool url get hostname 'https://example.com:8443/api'  # example.com
go tool url get port 'https://example.com:8443/api'      # 8443
```

**Out of scope:** HTTP requests, query mutation, URL resolution, normalization, reachability checks.

## 11. `ip` — `net/netip`

**Purpose:** Parse, normalize, and manipulate IPv4/IPv6 addresses and network prefixes.

```text
ip <command> [arguments]
```

| Subcommand | Arguments | Operation |
| --- | --- | --- |
| `normalize` | `<address>` | Canonical address form (`Addr.String`) |
| `mask` | `<prefix>` | Network prefix with host bits cleared (`Prefix.Masked`) |
| `contains` | `<prefix> <address>` | `Prefix.Contains` |
| `overlaps` | `<prefix1> <prefix2>` | `Prefix.Overlaps` |
| `next` | `<address>` | `Addr.Next` |
| `prev` | `<address>` | `Addr.Prev` |
| `unmap` | `<address>` | `Addr.Unmap` |
| `prefix` | `<address> <bits>` | `Addr.Prefix` (host bits retained) |

**Behavior**

- Support both IPv4 and IPv6 using `net/netip` parsing and formatting.
- Use positional strings only; no `-in` or `-out`.
- Require the exact number of arguments specified for each subcommand.
- Emit one canonical value followed by `\n` on stdout.
- `contains` and `overlaps` emit `true` or `false`. **Both valid Boolean outcomes exit `0`**; only malformed input or processing failures exit `1`.
- Reject invalid addresses, prefixes, and prefix lengths.
- If `next` or `prev` runs past the address-space boundary, report an error rather than printing an invalid zero-value address.
- Do not perform DNS resolution or network operations.

**Examples**

```sh
go tool ip normalize '2001:0db8:0:0::1'        # 2001:db8::1
go tool ip mask '192.168.1.123/24'              # 192.168.1.0/24
go tool ip contains '10.0.0.0/8' '10.1.2.3'    # true
go tool ip overlaps '10.0.0.0/8' '10.10.0.0/16' # true
go tool ip next '192.168.1.1'                 # 192.168.1.2
go tool ip unmap '::ffff:192.168.1.1'        # 192.168.1.1
go tool ip prefix '192.168.1.123' 24         # 192.168.1.123/24
```

**Out of scope:** DNS, range enumeration, subnet allocation, CIDR aggregation, interface configuration.

## 12. `uuid` — `uuid`

**Purpose:** Generate UUIDs or validate and normalize one UUID.

```text
uuid [-v version] [UUID]
```

| Flag | Default | Meaning |
| --- | --- | --- |
| `-v` | `4` | UUID version to generate: `4`, `7`, or `0` (nil UUID) |

**Behavior**

- With no positional argument, generate the selected UUID using `uuid.NewV4`, `uuid.NewV7`, or `uuid.Nil()`.
- With one positional argument, validate it using `uuid.Parse` and print its canonical lowercase form; `-v` is not allowed.
- Require zero or one positional argument. Invalid versions or UUIDs fail.
- Write exactly one UUID followed by `\n` to stdout.

**Examples**

```sh
go tool uuid
go tool uuid -v 7
go tool uuid -v 0
go tool uuid 550e8400-e29b-41d4-a716-446655440000
```

**Out of scope:** UUID versions other than 0, 4, and 7; UUID parsing modes beyond `uuid.Parse`.

## 13. `flate` — `compress/flate`

**Purpose:** Compress or decompress one byte stream using raw DEFLATE.

```text
flate [-in file] [-out file] [-d] [-level n]
```

| Flag | Default | Meaning |
| --- | --- | --- |
| `-in` | `-` | Input stream |
| `-out` | `-` | Output stream |
| `-d` | `false` | Decompress instead of compress |
| `-level` | `-1` | Compression level: `-2`, `-1`, or `0` through `9` |

**Behavior**

- Compress by default; decompress when `-d` is set.
- Use `flate.NewWriter` for compression and `flate.NewReader` for decompression.
- `-level` is compression-only; reject an explicitly provided `-level` together with `-d`.
- Input and output, diagnostics, exit status, and file publication follow the common CLI contract.
- Raw DEFLATE has no wrapper checksum or format marker; the input must be raw DEFLATE data.

**Examples**

```sh
go tool flate -in data.bin -out data.deflate
go tool flate -d -in data.deflate -out data.bin
```

**Out of scope:** GZIP/ZLIB framing, format detection, dictionaries, directory traversal.

## 14. `zip` — `archive/zip`

**Purpose:** Create a ZIP archive from a directory. Extraction and listing are out of scope.

```text
zip [-out file] [-level n] [-store] [-glob pattern] <directory>
```

| Flag | Default | Meaning |
| --- | --- | --- |
| `-out` | `-` | ZIP output file, or stdout |
| `-level` | `-1` | DEFLATE level: `-2`, `-1`, or `0` through `9` |
| `-store` | `false` | Store files without compression |
| `-glob` | empty | Include files matching a Go `filepath.Match` pattern; directories remain included |

**Behavior**

- Require exactly one positional argument naming an existing directory; archive its contents with relative slash-separated paths.
- Include directories and regular files. Reject unsupported file types and preserve directory entries.
- Use `os.Root.FS` for directory traversal and file access.
- Use DEFLATE by default; `-store` selects ZIP's Store method.
- Reject an output file inside the input directory. Publish file output only after the archive writer closes successfully.
- Input and output, diagnostics, exit status, and file publication follow the common CLI contract.

**Examples**

```sh
go tool zip -out dist.zip ./dist
go tool zip -level 9 -out dist.zip ./dist
go tool zip -store ./assets > assets.zip
```

**Out of scope:** extraction, listing, symlink preservation, ZIP64 controls, encryption, multiple source paths.

## 15. Example Makefile integration

```make
DIST := dist
ARCHIVE := $(DIST).tar.gz

.PHONY: build
build:
	go build -o $(DIST)/app ./cmd/app

$(DIST).tar: build
	go tool tar -out $@ $(DIST)

$(ARCHIVE): $(DIST).tar
	go tool gzip -in $< -out $@

$(ARCHIVE).sha256: $(ARCHIVE)
	go tool sha256 -in $< > $@

CONFIG_SHA := $(shell go tool sha256 -in config.json)
API_NAME := $(shell go tool url query-escape 'my service')
```

## 16. MVP acceptance checks

1. Every command builds without dependencies beyond the standard library on supported Go platforms.
2. Every byte-stream command accepts stdin with `-in -` (or the default); `tar` accepts its directory as the first and only positional argument.
3. `tar`, `gzip`, and `zlib` accept stdout with `-out -` (or the default).
4. All flags precede positional arguments; no alternative parsing behavior is required.
5. No progress, labels, or diagnostic messages contaminate stdout.
6. `gzip` and `zlib` round trips reproduce the original input exactly, including empty and binary inputs.
7. `flate` round trips reproduce the original input exactly, including empty and binary inputs.
8. ZIP archives contain the selected directory contents and can be read by standard ZIP readers.
9. `base64` and `hex` round trips reproduce the input exactly; malformed encodings fail.
10. SHA digests match standard test vectors and retain the specified output format.
11. URL operations match `net/url` behavior, including the distinction between query and path escaping.
12. IP operations match `net/netip`, including boundary and mixed IPv4/IPv6 cases.
13. TAR creation is repeatable byte-for-byte with unchanged source metadata and the same Go toolchain; normalization of timestamps and ownership is covered by tests.
14. Cross-platform TAR reproducibility is **tested separately**, particularly around file permission/executable bits and symlink behavior. It is not assumed automatically.
15. File-output commands never publish a known-incomplete artifact as successful.

## 17. Explicit non-goals

- Full parity with Unix/POSIX tools.
- Third-party CLI or compression packages.
- Recursive processing unless explicitly specified (`tar`).
- Automatic filenames, output extensions, or input deletion.
- Progress UI, colored output, or interactive prompts.
- A guarantee that GZIP/ZLIB compressed bytes remain identical across **different Go toolchain versions**. Format compatibility and successful round trips are required; exact compressor output is not stable across toolchain changes.

## 18. Standard-library references

- <https://pkg.go.dev/archive/tar>
- <https://pkg.go.dev/compress/gzip>
- <https://pkg.go.dev/compress/zlib>
- <https://pkg.go.dev/compress/flate>
- <https://pkg.go.dev/archive/zip>
- <https://pkg.go.dev/encoding/base64>
- <https://pkg.go.dev/encoding/hex>
- <https://pkg.go.dev/crypto/sha256>
- <https://pkg.go.dev/crypto/sha512>
- <https://pkg.go.dev/net/url>
- <https://pkg.go.dev/net/netip>
- <https://pkg.go.dev/uuid>
- <https://go.dev/doc/modules/managing-dependencies#tool-dependencies>
