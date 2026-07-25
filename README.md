# FakeJNI
Go FakeJNI implementation for calling JNI libraries from Go, with limited Android support.

# Example

The Linux example requires the Go toolchain selected by `go.mod`, cgo, `libdl`, and a C++11 compiler. It uses the JNI header bundled in this repository.

```bash
./example/java/build.sh
(cd example && go run .)
```

To build the native library elsewhere, pass an output path explicitly:

```bash
./example/java/build.sh /tmp/libhello.so
go run ./example -library /tmp/libhello.so
```

# Development

```bash
go fmt ./...
go vet ./...
go test ./...
go build ./...
go run golang.org/x/vuln/cmd/govulncheck@v1.6.0 ./...
```

Linux CI runs the same checks, including the native integration smoke test and Go vulnerability scan.

# TODO

* Implement additional JNI methods as required by supported native libraries
* Add platforms beyond Linux and Android
* Improve runtime isolation and the public API

# How it works

FakeJNI exposes JNI and JavaVM function tables to a native library. Supported calls cross the cgo boundary into Go and dispatch through an in-memory class, method, field, and object registry:

* *gojni* provides the high-level mock runtime, object storage, and handler registration.
* *fakejni* exposes the native ABI and forwards implemented operations to the singleton runtime.
* *android* provides a small set of configurable Android class mocks.
* *java* provides minimal basic Java class mocks.

The function table covers the JNI surface, but many operations remain unsupported. Implemented calls are in [fakejni/fakejni.go](fakejni/fakejni.go); fatal placeholders are in [fakejni/fakejni_nimpl.go](fakejni/fakejni_nimpl.go).

# Adding a class mock

You can add java classes mocks in gojni during the runtime by calling `AddClass` method with the class name. 

```go 
jni :=  gojni.GetJNI()
androidContextClass := jni.AddClass("android/content/Context")
androidContextClass.
    AddStaticFieldGetter("TELEPHONY_SERVICE", androidContentContextGetTELEPHONY_SERVICE).
    AddStaticFieldGetter("WIFI_SERVICE", androidContentContextGetWIFI_SERVICE).
    AddMethod("getSystemService", "(Ljava/lang/String;)Ljava/lang/Object;", androidContentContextGetSystemService).
    AddMethod("getContentResolver", "()Landroid/content/ContentResolver;", androidContentContextGetContentResolver)
```

The handler function is called when the action is called by JNI. The handler is called with the JNI State and arguments from the caller.
For a more detailed example, check the `android` and `java` packages.

# Android

Android uses a different linker than linux, so the binaries are "incompatible" with linux. 
Luckily golang compiles fine for android and you can use this for calling Android JNI libraries as well,
but you will need to do everything inside a android environment. You can create a docker image using the contents
of a x86-64 android vm and it will work fine. I have a working android docker at https://hub.docker.com/repository/docker/racerxdl/android

Besides that, you can write the golang app normally and when building:

```bash
# Set the path correctly for your NDK bundle.
export CC=/opt/google/android/android-sdk-linux/ndk-bundle/toolchains/llvm/prebuilt/linux-x86_64/bin/i686-linux-android21-clang
CGO_ENABLED=1 GOOS=android CGO_CXXFLAGS=-std=c++17 CGO_CFLAGS="-I$NDK/sysroot/usr/include" go build -o androidexec
```

Then you can send `androidexec` file to the docker machine and run it from there.