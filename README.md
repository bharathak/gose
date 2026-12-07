# gose - Go Swiss Ephemeris

`gose` is a fast, memory-safe, zero-allocation Go interface binding for the [Swiss Ephemeris](https://www.astro.com/swisseph/) C library.

## Installation

Because this package uses CGO to link against the Swiss Ephemeris C library, you must compile and install the C library (`libswe`) first.

### 1. Build the Swiss Ephemeris C Library

The source code for the C library is located at `https://github.com/aloistr/swisseph`.

#### Linux (x86_64, ARM64)
1. Navigate to the source directory:
   ```bash
   cd swisseph
   ```
2. Build the shared library (using `-O3` for numerical performance and `-DTLSOFF` so C state is shared cleanly across Go's M:N OS threads; `gose` also automatically synchronizes per-thread TLS state if linked against a default `libswe.so`):
   ```bash
   make CFLAGS="-O3 -g -Wall -fPIC -DTLSOFF" libswe.so
   ```
   *Or directly with `cc`:*
   ```bash
   cc -O3 -g -Wall -fPIC -DTLSOFF -c swedate.c swehouse.c swejpl.c swemmoon.c swemplan.c sweph.c swephlib.c swecl.c swehel.c
   cc -shared -o libswe.so swedate.o swehouse.o swejpl.o swemmoon.o swemplan.o sweph.o swephlib.o swecl.o swehel.o -lm -ldl
   ```
3. Install the library:
   ```bash
   sudo cp libswe.so /usr/local/lib/
   sudo ldconfig
   ```

#### macOS (Intel, Apple Silicon)
1. Navigate to the source directory:
   ```bash
   cd swisseph
   ```
2. Build the dynamic library:
   ```bash
   cc -O3 -g -Wall -fPIC -c swedate.c swehouse.c swejpl.c swemmoon.c swemplan.c sweph.c swephlib.c swecl.c swehel.c
   cc -dynamiclib -Wl,-install_name,@rpath/libswe.dylib -o libswe.dylib swedate.o swehouse.o swejpl.o swemmoon.o swemplan.o sweph.o swephlib.o swecl.o swehel.o -lm
   ```
3. Install the library:
   ```bash
   sudo cp libswe.dylib /usr/local/lib/
   ```

#### Windows (x86, x64, ARM64)
1. Navigate to `swisseph`.
2. Build `swedll64.dll` and its import library `libswedll64.a` (use MinGW-w64 GCC on `x86`/`x64`, or [llvm-mingw](https://github.com/mstorsjo/llvm-mingw) / MSYS2 `CLANGARM64` `clang` on Windows `ARM64` — `gose` links `-lswedll64` across all Windows architectures):
   ```bash
   cc -O3 -g -Wall -DTLSOFF -c swedate.c swehouse.c swejpl.c swemmoon.c swemplan.c sweph.c swephlib.c swecl.c swehel.c
   cc -shared -o swedll64.dll swedate.o swehouse.o swejpl.o swemmoon.o swemplan.o sweph.o swephlib.o swecl.o swehel.o -Wl,--out-implib,libswedll64.a -lm
   ```
   *(If cross-compiling for Windows ARM64 with `llvm-mingw`, replace `cc` with `aarch64-w64-mingw32-clang` and set `CC=aarch64-w64-mingw32-clang GOOS=windows GOARCH=arm64 CGO_ENABLED=1` when building Go.)*
3. Place `swedll64.dll` in your `PATH` or alongside your Go executable, and ensure `libswedll64.a` is in your linker path (e.g., via `CGO_LDFLAGS="-L/path/to/swisseph"`).

### 2. Use the Go Package

After the C library is installed, import `gose` in your project:

```go
import "github.com/bharathak/gose"
```

## Testing the Installation

If `libswe` is installed in a standard system path (such as `/usr/local/lib` or `/opt/homebrew/lib`), you can run the example directly:

```bash
cd gose/example
go run main.go
```

If `libswe` was built in a custom directory without installing it system-wide, point `CGO_LDFLAGS` to your `swisseph` build directory:

```bash
cd gose/example
# Linux / macOS:
CGO_LDFLAGS="-L/path/to/swisseph -Wl,-rpath,/path/to/swisseph" go run main.go

# Windows (PowerShell, with swedll64.dll in PATH or current directory):
$env:CGO_LDFLAGS="-LC:/path/to/swisseph"; go run main.go
```

## Features
- **100% Swiss Ephemeris Parity**: All 107 exported C functions and all constants from `swephexp.h` and `sweph.h` are bound (including JPL DE441 defaults, Stephenson et al. 2020 Delta T, `GetDenum`, analytic house cusp speeds, and the `swe_sidtime0` 1850/2050 continuity fix).
- **Zero-Allocation Core & Pure-Go Hot Paths**: Ephemeris calculations run at native C speed with `0 B/op` and `0 allocs/op`, while stateless calendar, coordinate transformation (`Cotrans`, `CotransSp`), refraction (`Refrac`, `RefracExtended`), formatting (`Cs2*`), angle normalization, and name lookup (`HouseName*`, `GetAyanamsaName`) routines execute in pure Go with zero CGo overhead.
- **Memory, Input & Thread Safe**: Full bounds protection on all input/output slices (including 37-cusp Gauquelin sectors, 512-byte fixed star buffers, and 4096-byte model buffers), NUL-termination guarantees, `NaN`/`±Inf` infinite-loop DoS prevention, and automatic cross-thread TLS synchronization & cleanup under Go's M:N scheduler.
- **Idiomatic Go Helpers**: Ergonomic helpers for `time.Time` (`JuldayTime`, `RevjulTime`), structured coordinates (`CalcUtSimple`), house results (`HousesSimple`), and string APIs (`VersionStr`, `GetLibraryPathStr`, `SetEphePathStr`, `SetJplFileStr`, `GetPlanetNameStr`, `HouseNameStr`).
- **Comprehensive Test Suite**: Unit, edge-case, C-parity, memory-safety, and race-detector verified (`go test -race`).

## License
This project is licensed under the GNU Affero General Public License v3 (AGPLv3). See `LICENSE` for details.
