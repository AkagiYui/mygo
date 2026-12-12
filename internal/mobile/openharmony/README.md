# Experimental HarmonyOS host for MyGo beta11

This port adapts the MIT-licensed [ohos-wire host](https://github.com/yuuko-1410/mygo-harmony/tree/0210ad81d617ceeb672559737d2389916c48d592) to AkagiYui/mygo v1.0.0-beta.11-mobile.1. The original license is in the root of this repository. The EntryAbility template retains its Apache 2.0 notice.

Use stock Go with GOOS=android GOARCH=arm64, the OpenHarmony NDK, cgo, the netgo and openharmony tags and c-shared mode. The app links its entry library with entry/src/main/cpp/napi_init.cpp and packages the ArkTS host and type declarations in entry/src/main. See remote-assistant/scripts/build-harmony-mygo-hap.sh for the complete link and packaging command. No custom Go distribution or mygo CLI subcommand is required.

Run go generate ./internal/mobile/wire after changing the protocol. The generator also writes Wire.ets and HostStubs.ets. Run go test ./internal/mobile ./internal/mobile/wire/... to check the generated files and mobile dispatch.

Plugin surfaces appear as child XComponents named <viewType>-<windowID>. Implement the optional C symbol mygo_ohos_bind_component in the application to register native component callbacks. Plugins must leave the main EGL surface and window binding intact. The current host hides plugin surfaces when covered by Go overlays. Full clipping, multi-window behavior and unimplemented host calls still need validation.
