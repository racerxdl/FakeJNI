#!/usr/bin/env bash
set -euo pipefail

script_dir="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)"
output="${1:-${script_dir}/libhello.so}"

"${CXX:-g++}" -std=c++11 -shared -fPIC \
    -I"${script_dir}/../../fakejni/include" \
    "${script_dir}/HelloJNI.cpp" \
    -o "${output}"
