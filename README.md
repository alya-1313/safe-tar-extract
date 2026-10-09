# safe-tar-extract

Safely extract tar archives by rejecting absolute paths, parent segments, and unsupported entry types before writing anything under the destination directory.

## Quick start

```sh
go build -o safeextract .
./safeextract bundle.tar --dir out/
```

A typical run prints a JSON summary:

```json
{
  "archive": "bundle.tar",
  "destination": "out/",
  "files": 12,
  "bytes": 48213
}
```

To work from source:

```sh
git clone https://github.com/alya-1313/safe-tar-extract
cd safe-tar-extract
go test ./...
```

## How it works

The extractor reads one tar entry at a time. Each entry name is checked before the destination path is built:

- absolute names such as `/etc/passwd` are rejected;
- any `..` path segment is rejected, even if it would resolve inside the destination;
- backslashes are rejected so a single archive behaves the same on every platform;
- only regular files and directories are written; links and special entries fail closed.

Regular files are created with mode `0644`, directories with `0755`, and the final target is verified to stay under the requested destination.

## Options

| Flag | Required | Description |
| --- | --- | --- |
| `--dir` | yes | Destination directory. Created if missing. |
| `--dir=out/` | yes | Equivalent inline form. |
| archive | yes | Path to the tar file to extract. |

Exit codes:

- `0`: archive extracted and summary printed;
- `1`: extraction failed, for example due to an unsafe entry;
- `2`: command line usage error.

## Output format

The command writes one JSON object to stdout:

```json
{"archive":"bundle.tar","destination":"out/","files":2,"bytes":14}
```

`files` counts regular files written, not directory entries. `bytes` is the total number of file bytes copied.

## Project layout

```text
main.go         command line parsing and JSON summary
extract.go      tar walking, path checks, file creation
extract_test.go path guard and extraction tests
```

## Development and tests

```sh
gofmt -w .
go vet ./...
go test ./...
```

The tests build small tar archives in temporary directories and verify both successful extraction and rejection of unsafe names.

## Limitations

The extractor does not preserve ownership, timestamps, or extended attributes. It intentionally rejects hard links, symbolic links, devices, and other special entries instead of trying to recreate them.

## License

MIT. See `LICENSE`.
