# zerohttp config

[![test](https://github.com/zerohttp-dev/config/actions/workflows/test.yaml/badge.svg)](https://github.com/zerohttp-dev/config/actions/workflows/test.yaml)
[![Coverage Status](https://coveralls.io/repos/github/zerohttp-dev/config/badge.svg?branch=master)](https://coveralls.io/github/zerohttp-dev/config?branch=master)

Configuration loader for zerohttp applications. It reads TOML or YAML files, environment variables, and command-line flags, and resolves them with a fixed precedence:

```text
flags > environment > config file > defaults
```

## Installation

```bash
go get go.zerohttp.dev/config/v2
```

## Quick start

```go
package main

import (
	"errors"
	"log"

	"go.zerohttp.dev/config/v2"
)

func main() {
	loader := config.New("myservice")
	if err := loader.Bind("addr", "server.addr", ":8080", "HTTP listen address"); err != nil {
		log.Fatal(err)
	}
	if err := loader.Bind("metrics-enabled", "metrics.enabled", true, "enable metrics"); err != nil {
		log.Fatal(err)
	}

	if err := loader.Load(); err != nil {
		if errors.Is(err, config.ErrHelp) {
			return
		}
		log.Fatal(err)
	}

	addr, err := loader.Get[string]("server.addr")
	if err != nil {
		log.Fatal(err)
	}

	raw, ok := loader.Raw("metrics.enabled")
	log.Printf("addr=%s metrics=%v set=%v", addr, raw, ok)
}
```

The application name sets the environment prefix to `MYSERVICE` and the default config file search paths to `.`, `/etc/myservice/`, and `$HOME/.config/myservice`.

## Registering a struct

`Register` creates flags and defaults from struct fields. `Unmarshal` decodes the resolved values back into the struct.

```go
type Config struct {
	Server struct {
		Addr string `mapstructure:"addr" flag:"addr" usage:"HTTP listen address"`
	} `mapstructure:"server"`
}

cfg := Config{}
cfg.Server.Addr = ":8080"

loader := config.New("myservice")
if err := loader.Register(&cfg); err != nil {
	log.Fatal(err)
}
if err := loader.Load(); err != nil {
	log.Fatal(err)
}
if err := loader.Unmarshal(&cfg); err != nil {
	log.Fatal(err)
}
```

Names default to the lower-cased `mapstructure` key with dots and underscores replaced by hyphens. Use `flag:"name"` to override a flag name, `flag:"-"` to skip a flag, and `usage:"..."` for help text. Fields whose names look sensitive (`Secret`, `Password`, `Token`, `Credential`, `APIKey`, `PrivateKey`, `HMACKey`, `DSN`, `DatabaseURL`, names ending in `Key`, and similar) never get a flag, and neither does a string field whose default is a URL containing userinfo, so their defaults cannot appear in `--help` or in argv; set those values with environment variables or the config file, and add `flag:"-"` to make the intent explicit. A field for which `Register` skips the flag through `flag:"-"` or the sensitive-name rule is still registered: `WithStrict` accepts its config file key, and its environment variable and config file value are resolved like any other setting. Explicit `Bind`, `BindSlice`, and `BindMap` registrations override `Register` fields with the same key, regardless of registration order.

`Unmarshal` rejects recursive struct types and unexported squashed pointer fields, which cannot be allocated through reflection, with an error instead of panicking.

## Environment variables

Environment names are the upper-cased application name plus the config key with dots replaced by underscores:

```text
MYSERVICE_SERVER_ADDR
MYSERVICE_METRICS_ENABLED
```

Slices accept comma-separated values or a JSON array. Environment variables and flags use the same slice syntax: elements are split with CSV rules, so quotes protect commas and empty elements are preserved. Maps accept comma-separated `key=value` pairs or a JSON object:

```text
MYSERVICE_ORIGINS=https://a.example,https://b.example
MYSERVICE_ORIGINS=["https://a.example","https://b.example"]
MYSERVICE_LABELS=env=prod,tier=web
```

Values are read once by `Load`. Changing the environment afterwards does not affect the loader.

## Config files

The file is selected by `--config`, then `MYSERVICE_CONFIG`, then `WithConfigFile`, then the first file named `config.<ext>` in the search paths. The default type is TOML; use `WithConfigType("yaml")` for YAML. Only the configured type is searched, so a stray `config.json` cannot replace `config.toml`. For YAML, both `.yaml` and `.yml` are accepted. An explicit file with an unrecognized extension is rejected, while an extensionless explicit file is read using the configured type.

`WithSearchPath` appends to the search paths, `WithRequireConfigFile` makes a missing file an error, and `WithStrict` rejects config file keys that were not registered. Fields registered by `Register` without a flag count as registered, and a scalar or array value that shadows a registered nested key is rejected. A searched file is ignored only when it does not exist; other `stat` errors, such as permission denied, are returned. Errors redact URL userinfo from config paths, so a DSN supplied through `--config` or `MYSERVICE_CONFIG` does not leak its credentials. `WithShorthand` assigns a one-character shorthand to a flag registered with `Bind`, `BindSlice`, `BindMap`, or `Register`. Config file permission checks are enabled by default: before reading, `Load` rejects files that are readable or writable by group or other users, and on Unix files not owned by the current user. On macOS, ACLs are inspected too, and a file with an ACL allow entry for a group or another user is rejected; if the ACLs cannot be inspected, the file is rejected. Use `WithoutConfigFilePermissionCheck` when another mechanism protects the file.

## API

| Method | Description |
|---|---|
| `Bind` | Register a scalar flag and key, returning an error on duplicates |
| `BindSlice` | Register a slice flag and key |
| `BindMap` | Register a string-keyed map flag and key |
| `Register` | Create flags and defaults from a struct |
| `Load` | Parse flags, read the config file, and resolve values |
| `Unmarshal` | Decode the effective configuration into a struct |
| `Get[T]` | Read a typed scalar, returning `ErrNotSet` when unset |
| `GetSlice[T]` | Read a typed slice, returning `ErrNotSet` when unset |
| `GetStringMap[T]` | Read a typed map, returning `ErrNotSet` when unset |
| `Raw` | Read the undecoded value and whether it is set |
| `IsSet` | Report whether a key has an effective value |
| `IsExplicit` | Report whether a value came from a flag, environment, or file |

`FlagSet` returns the flag set so applications can add flags that do not have a config key. `Args` returns the positional arguments left after parsing. `ConfigPath` returns the file that was read.

## Development

```bash
make test
make lint
make audit
```

Go 1.27 or newer is required.

## License

MIT License, see [LICENSE](LICENSE) for details.
