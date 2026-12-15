[![Build And Test](https://github.com/Open-CMSIS-Pack/generator-bridge/actions/workflows/ci.yml/badge.svg)](https://github.com/Open-CMSIS-Pack/generator-bridge/actions/workflows/ci.yml)
[![Markdown](https://github.com/Open-CMSIS-Pack/generator-bridge/actions/workflows/markdown.yml/badge.svg)](https://github.com/Open-CMSIS-Pack/generator-bridge/actions/workflows/markdown.yml)
[![TPIP](https://github.com/Open-CMSIS-Pack/generator-bridge/actions/workflows/tpip-check.yml/badge.svg)](https://github.com/Open-CMSIS-Pack/generator-bridge/actions/workflows/tpip-check.yml)

[![Maintainability](https://qlty.sh/badges/b857d2f6-41ee-4e0a-85fd-5b0dbe9832ca/maintainability.svg)](https://qlty.sh/gh/Open-CMSIS-Pack/projects/generator-bridge)
[![Test Coverage](https://qlty.sh/badges/b857d2f6-41ee-4e0a-85fd-5b0dbe9832ca/test_coverage.svg)](https://qlty.sh/gh/Open-CMSIS-Pack/projects/generator-bridge)
[![OpenSSF Scorecard](https://api.securityscorecards.dev/projects/github.com/Open-CMSIS-Pack/generator-bridge/badge)](https://securityscorecards.dev/viewer/?uri=github.com/Open-CMSIS-Pack/generator-bridge)

# generator_bridge

Reference examples of a generator bridge. E.g. STCubeMX_Bridge

## Forwarding `build-scope`

For each context, the bridge reads the bootstrap component whose `generator.id` matches
the generator in the build index. It copies an explicit `build-scope` from that component
in `*.cbuild-gen.yml` to the groups and components it writes to `*.cgen.yml`.
An item with its own scope keeps that value. CubeMX currently generates groups only.

For example, setting `build-scope: include` on the CubeMX bootstrap component lets a
library compile the generated sources. The resulting import contains entries like this one.

```yaml
generator-import:
  groups:
    - group: CubeMX
      build-scope: include
      files:
        - file: Src/main.c
```

With no explicit scope, the bridge omits the key. `csolution` then includes generated
sources in executables and excludes them from libraries. Headers and include paths
remain available in both cases. Regenerate the import after changing the bootstrap scope.
