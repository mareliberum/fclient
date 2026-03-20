@echo off

set ABI=arm64-v8a

set ANDROID_NDK=D:\programs\androidSdk\ndk\26.3.11579264
set TOOL_CHAIN=%ANDROID_NDK%\build\cmake\android.toolchain.cmake
set CMAKE=D:\programs\androidSdk\cmake\3.22.1\bin\cmake.exe
set NINJA=D:\programs\androidSdk\cmake\3.22.1\bin\ninja.exe

mkdir %ABI%
cd %ABI%

%CMAKE% ..\..\mbedtls ^
-GNinja ^
-DCMAKE_MAKE_PROGRAM=%NINJA% ^
-DCMAKE_SYSTEM_NAME=Android ^
-DANDROID_PLATFORM=android-21 ^
-DANDROID_ABI=%ABI% ^
-DCMAKE_TOOLCHAIN_FILE=%TOOL_CHAIN% ^
-DCMAKE_CXX_FLAGS=-DSPDLOG_COMPILED_LIB

%CMAKE% --build .