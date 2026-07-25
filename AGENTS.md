# Repository Guidelines

## Project Overview

FakeJNI is a Go/cgo library that lets native JNI libraries run against a partial, in-memory JNI/JavaVM implementation instead of a real JVM. It targets Linux and Android. JNI coverage is intentionally incomplete: implemented entry points live in `fakejni/fakejni.go`; fatal placeholders live in `fakejni/fakejni_nimpl.go`.

## Architecture & Data Flow

1. Application code obtains the process-wide `*gojni.JNIState` with `gojni.GetJNI()` and explicitly registers mocks through `java.InitBasicJava`, `android.InitAndroid`, or `AddClass(...).AddMethod(...)` chains. There is no automatic Java/Android initialization.
2. `fakejni/fakejni.h` builds `JNINativeInterface` and `JNIInvokeInterface` tables. `fakejni.GetJNIEnv()` and `fakejni.GetJVM()` expose pointers to them.
3. A native library calls a JNI table slot. The cgo-exported `JNI_*`/`JVM_*` function in `fakejni/` converts C values and delegates to the singleton `JNIState`.
4. `JNIState` resolves slash-form class names; `JClassHolder` resolves a member by name plus its exact JNI descriptor and invokes a Go handler.
5. Handlers synchronously inspect `JNIMethodArgs`, read or allocate mock objects, and return integer JNI handles. `JNIState` maps own class/object data and track local frames, global references, and exception state.

Dependency direction: `example -> fakejni + gojni`; `fakejni`, `java`, and `android` depend on `gojni`. This is a registry/handler runtime, not a bytecode interpreter or JVM.

## Key Directories

- `gojni/`: Core runtime, class/member registries, argument descriptors, object handles, and reference lifecycle.
- `fakejni/`: Go/cgo ABI bridge, JNI/JavaVM function tables, C headers, implemented calls, and unsupported stubs.
- `java/`: Opt-in minimal `java/lang/Class` and `ClassLoader` mocks.
- `android/`: Opt-in Android mocks plus configurable fake device/settings state.
- `example/`: Linux `dlopen` integration example and Java/C++ sample library.

## Development Commands

Run standard Go commands from the repository root; there is no Makefile or task runner.

```bash
go mod download
go build ./...
go test ./...
go vet ./...
go run golang.org/x/vuln/cmd/govulncheck@v1.6.0 ./...
go fmt ./...
```

`go build ./...`, `go test ./...`, `go vet ./...`, and `govulncheck` are expected to pass and are enforced by `.github/workflows/ci.yml`. The test command includes the native integration smoke test.

Build and run the example from the repository root:

```bash
./example/java/build.sh
(cd example && go run .)
```

The build script uses the bundled JNI header and accepts an optional output path:

```bash
./example/java/build.sh /tmp/libhello.so
go run ./example -library /tmp/libhello.so
```

## Code Conventions & Common Patterns

- Use default `gofmt`; no third-party formatter or linter is configured. Format changed Go files only.
- Preserve cgo ABI details exactly: canonical `JNI_*`/`JVM_*` names, `//export` comments, C signatures, numeric type mappings, allocation/free ownership, and function-table order.
- Register classes with JVM internal names (`android/content/Context`) and full descriptors (`(Ljava/lang/String;)Ljava/lang/Object;`). Member identity is name plus descriptor.
- Use the fluent registration API. Handlers have the shape `func(*gojni.JNIState, gojni.JNIMethodArgs) gojni.JObject`; instance handlers receive the receiver at `args[0]`.
- Exported Go APIs use PascalCase. Existing package-private mock handlers often encode Java class/member names, for example `classLoader_findClass` and `androidContentContextGetSystemService`; follow the local package pattern.
- Core lookups generally return `(value, error)`. ABI wrappers log failures and return sentinel handles; malformed mock arguments may panic. Unsupported JNI functions call `log.Fatal`. Do not silently replace these boundary semantics.
- To implement a JNI operation, add its exact implementation to `fakejni/fakejni.go` and remove the matching placeholder from `fakejni/fakejni_nimpl.go`; never leave duplicate exported symbols.
- State management is process-global and mutable. There are no locks, goroutines, contexts, or async dispatch patterns. Initialize/register before native calls and do not mutate registries concurrently without adding explicit synchronization.
- There is no DI framework. Passing `*JNIState` into handlers and initializer functions is the dependency boundary; avoid introducing a second state/registry pattern.

## Important Files

- `go.mod`: Module path, Go 1.25 language directive, Go 1.26.5 toolchain, and dependencies.
- `gojni/jnistate.go`: Singleton runtime, dispatch, allocation, strings, and reference frames.
- `gojni/jclass.go`: Fluent class/member registration and handler lookup.
- `gojni/args.go`: JNI descriptor parsing and handler argument contract.
- `fakejni/fakejni.h`: Native function tables and variadic argument marshalling.
- `fakejni/types.h`: Shared C/Go argument ABI.
- `fakejni/fakejni.go`: Implemented cgo-exported JNI operations.
- `fakejni/fakejni_nimpl.go`: Fatal placeholders for unsupported operations.
- `fakejni/include/jni.h`: Bundled JNI ABI declarations; avoid unrelated edits.
- `android/android.go`, `java/java.go`: Canonical mock-registration examples.
- `example/main.go`, `example/java/build.sh`: Native loading and sample build path. The script uses `fakejni/include/jni.h` and accepts an optional output path. Keep `HelloJNI.java`, `.h`, and `.cpp` signatures synchronized; the script does not regenerate the header.

## Runtime/Tooling Preferences

- Use Go modules. `go.mod` keeps a Go 1.25 language baseline and selects the patched Go 1.26.5 toolchain.
- cgo and a working C compiler are required. The example additionally requires Linux/POSIX `dlopen`, `libdl`, and a C++11 compiler; it uses the repository's bundled JNI header.
- No Node/Bun package manager, Gradle build, or container definition exists. Linux CI is defined in `.github/workflows/ci.yml`.
- Android builds require an NDK clang toolchain and `CGO_ENABLED=1`. The README recipe remains environment-specific; validate target architecture and NDK paths before using it.
- Built `*.so`, `*.class`, test binaries, and coverage `*.out` files are ignored and should not be committed.

## Testing & QA

- Tests use Go's standard `testing` package. Pure-Go regression tests cover descriptor parsing, registration/dispatch, strings, and local/global reference lifecycle in `gojni/`.
- `example/integration_test.go` builds the sample C++ library and executable in a temporary directory, invokes the JNI path, and verifies native output. It requires Linux, cgo, and `g++` (or compatible `CXX`).
- There is no third-party test framework or coverage threshold.
- Tests that replace the process-global JNI state must not run in parallel; restore it with `t.Cleanup` to prevent order dependence.
- Exercise ABI-sensitive behavior explicitly: variadic argument conversion, receiver position, string acquire/release ownership, local/global references, sentinels, and unsupported fatal paths (the latter in subprocesses).
- Before claiming a change is complete, run `go build ./...`, `go test ./...`, `go vet ./...`, and `go run golang.org/x/vuln/cmd/govulncheck@v1.6.0 ./...`.
