# Downloading and Installing

## Download pre-built binaries

Please download the binaries from the @RELEASES@ page.

To compile it from source, see [Build from source](#build-from-source).

@[:markdown](brew_install.md)

## Build from source

@GO@ 1.27 or newer is needed to build from source. The probe uses
`tls.SecP256r1MLKEM768` and `tls.SecP384r1MLKEM1024` from the standard
library. There are no other dependencies.

```bash
git clone https://github.com/muquit/pqc-probe.git
cd pqc-probe
make build_native
./pqc-probe -version
```

`make build_native` sets the version from the `VERSION` file. Compiling with
`go build` shows the version as `dev`.

Cross-platform binaries and the Homebrew formula are built with
@GO_XBUILD_GO@. Run `make build` to build all platforms listed in
`platforms.txt`.
