[![Build And Test](https://github.com/Open-CMSIS-Pack/generator-bridge/actions/workflows/ci.yml/badge.svg)](https://github.com/Open-CMSIS-Pack/generator-bridge/actions/workflows/ci.yml)
[![Markdown](https://github.com/Open-CMSIS-Pack/generator-bridge/actions/workflows/markdown.yml/badge.svg)](https://github.com/Open-CMSIS-Pack/generator-bridge/actions/workflows/markdown.yml)
[![TPIP](https://github.com/Open-CMSIS-Pack/generator-bridge/actions/workflows/tpip-check.yml/badge.svg)](https://github.com/Open-CMSIS-Pack/generator-bridge/actions/workflows/tpip-check.yml)

[![Maintainability](https://qlty.sh/badges/b857d2f6-41ee-4e0a-85fd-5b0dbe9832ca/maintainability.svg)](https://qlty.sh/gh/Open-CMSIS-Pack/projects/generator-bridge)
[![Test Coverage](https://qlty.sh/badges/b857d2f6-41ee-4e0a-85fd-5b0dbe9832ca/test_coverage.svg)](https://qlty.sh/gh/Open-CMSIS-Pack/projects/generator-bridge)
[![OpenSSF Scorecard](https://api.securityscorecards.dev/projects/github.com/Open-CMSIS-Pack/generator-bridge/badge)](https://securityscorecards.dev/viewer/?uri=github.com/Open-CMSIS-Pack/generator-bridge)

# generator_bridge

Reference examples of a generator bridge. E.g. STCubeMX_Bridge

## Inheriting `build-scope`

Debug and Release can share a `*.cgen.yml` file. The bridge leaves inherited scopes
unset so `csolution` can apply the CubeMX bootstrap component's `build-scope` per
context. An explicit scope on an imported item takes precedence.

By default, `csolution` includes generated sources in executables and excludes them
from libraries. Set `build-scope: include` on the bootstrap component to compile
generated sources in a library. Headers and include paths remain available in both cases.
