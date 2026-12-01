<p align="center">
  <img src="assets/qpack-transparent.png"
       alt="QPACK Gopher"
       width="300">
</p>

# cirnet-qpack

![GitHub repo size](https://img.shields.io/github/repo-size/cirnetlab/cirnet-qpack)
[![codecov](https://codecov.io/gh/cirnetlab/cirnet-qpack/graph/badge.svg?token=3G2Vj9CfzU)](https://codecov.io/gh/cirnetlab/cirnet-qpack)
[![CodSpeed](https://img.shields.io/endpoint?url=https://codspeed.io/badge.json)](https://app.codspeed.io/cirnetlab/cirnet-qpack?utm_source=badge)

This is a minimal QPACK ([RFC 9204](https://datatracker.ietf.org/doc/html/rfc9204)) implementation in Go. It reuses the Huffman encoder / decoder code from the [HPACK implementation in the Go standard library](https://github.com/golang/net/tree/master/http2/hpack).

It is fully interoperable with other QPACK implementations (both encoders and decoders). It supports both static and dynamic tables with character strings (including Huffman encoding).

## Steps To Follow

### Step 1: Add a Git Submodule

* Add Submodule:
```bash
git submodule add https://github.com/cirnetlab/cirnet-qif.git interop/qifs
```

* If Git reports that the submodule data already exists locally, use:
```bash
# This command is executed when adding a submodule fails
git submodule add --force https://github.com/cirnetlab/cirnet-qif.git interop/qifs
```

### Step 2: Synchronize Submodules

```bash
git submodule sync --recursive
```

### Step 3: Initialize and update submodules

* Install the [QPACK interop files](https://github.com/cirnetlab/cirnet-qif/) by running:
```bash
git submodule update --init --recursive
```

### Step 4: Check the configuration

* Then run the tests:
```bash
git submodule status
go test -v ./interop
```

---

## Troubleshooting: Reinstall QIFS Submodule

If the QIFS submodule is corrupted or cannot be initialized, remove its local data and reinstall it using the following PowerShell commands.

### Step 1: Deinitialize the Submodule
```bash
git submodule deinit -f interop/qifs
```

### Step 2: Remove Local Submodule Data
```powershell
if (Test-Path "interop/qifs") {
    Remove-Item -Recurse -Force "interop/qifs"
}

if (Test-Path ".git/modules/interop/qifs") {
    Remove-Item -Recurse -Force ".git/modules/interop/qifs"
}
```

### Step 3: Reinstall the Submodule
```bash
git submodule sync --recursive
git submodule update --init --recursive interop/qifs
```

### Step 4: Verify the Submodule
```bash
git submodule status
```

## Common Commands

```bash
go mod tidy
golangci-lint fmt
golangci-lint run
go build ./...
go test -v ./...
```

## Benchmarks

The benchmarks cover the encoder and the decoder, on small header blocks of each field type and on a real HTTP/3 request trace (`example/fb-req-hq.out.0.0.0`). Run them with:

```bash
go test -bench=. ./...
```

## License

The code is licensed under the LicenseRef-CIRNETLAB-Proprietary-1.0. The logo and brand assets fall under the scope of LicenseRef-CIRNETLAB-Proprietary-1.0. See [assets/LICENSE.md](https://github.com/cirnetlab/cirnet-qpack/blob/master/LICENSE) for the full usage policy and details.
