// Package config loads application configuration from a TOML file,
// environment variables, and command-line flags.
//
// It packages the conventions used by the zerohttp starter and examples:
// an application name drives the environment prefix and the config file
// search paths, flags override environment variables, environment variables
// override the config file, and the config file overrides defaults.
//
// Register flags explicitly and read the effective values after Load:
//
//	loader := config.New("myservice")
//	if err := loader.Bind("addr", "server.addr", ":8080", "HTTP listen address"); err != nil {
//	    log.Fatal(err)
//	}
//	if err := loader.Bind("metrics-enabled", "metrics.enabled", true, "enable Prometheus metrics"); err != nil {
//	    log.Fatal(err)
//	}
//
//	// Application-specific flags share the same flag set and do not need a
//	// config key.
//	loader.FlagSet().Bool("debug", false, "enable debug endpoints")
//
//	if err := loader.Load(); err != nil {
//	    if errors.Is(err, config.ErrHelp) {
//	        return
//	    }
//	    log.Fatal(err)
//	}
//
//	addr, err := loader.Get[string]("server.addr")
//	if err != nil {
//	    log.Fatal(err)
//	}
//	fmt.Println(addr)
//	debug, _ := loader.FlagSet().GetBool("debug")
//	fmt.Println(debug, loader.Args())
//
// Load resolves every registered value once. It returns an error when a flag,
// environment variable, or config file value cannot be converted to the
// registered type without truncation; the getters report the same errors for
// unregistered keys. Get returns ErrNotSet when a key has no effective value,
// and Raw returns the undecoded value together with a set flag.
//
// Or derive the flags and defaults from a config struct:
//
//	type Config struct {
//	    Server struct {
//	        Addr string `mapstructure:"addr" flag:"addr" usage:"HTTP listen address"`
//	    } `mapstructure:"server"`
//	}
//
//	cfg := Config{}
//	cfg.Server.Addr = ":8080" // defaults
//
//	loader := config.New("myservice")
//	if err := loader.Register(&cfg); err != nil {
//	    log.Fatal(err)
//	}
//	if err := loader.Load(); err != nil {
//	    log.Fatal(err)
//	}
//	if err := loader.Unmarshal(&cfg); err != nil {
//	    log.Fatal(err)
//	}
//
// Scalars, slices, and maps can also be registered and read generically:
//
//	if err := loader.Bind("port", "server.port", 8080, "HTTP port"); err != nil {
//	    log.Fatal(err)
//	}
//	if err := loader.BindSlice("tags", "tags", []string{"a"}, "tags"); err != nil {
//	    log.Fatal(err)
//	}
//	if err := loader.BindMap("labels", "labels", map[string]string{"env": "prod"}, "labels"); err != nil {
//	    log.Fatal(err)
//	}
//	port, err := loader.Get[int]("server.port")
//	tags, err := loader.GetSlice[string]("tags")
//	labels, err := loader.GetStringMap[string]("labels")
//
// Register creates a flag and default for every supported scalar field and for
// the supported slice and map types listed in [Loader.Register]. Names default
// to the lower-cased mapstructure key with dots and underscores replaced by
// hyphens, so server.metrics_enabled becomes --server-metrics-enabled. Use
// flag:"name" to override a name, flag:"-" to skip a flag, and usage:"..." for
// help text. Fields whose names look sensitive (containing secret, password,
// passwd, token, credential, apikey, accesskey, privatekey, signingkey,
// clientkey, hmac, dsn, or databaseurl, or ending in key) never get a flag, and
// neither does a string field whose default is a URL with userinfo, so those
// defaults cannot appear in --help or in argv; supply those values through
// environment variables or the config file and use flag:"-" to make the intent
// explicit. A skipped supported field keeps its default, and flag:"-" on a
// nested struct skips flags for that whole subtree. A field without a flag is
// still registered: WithStrict accepts its config file key, and its
// environment variable and config file value are resolved like any other
// setting. Explicit
// registrations can be mixed with Register, and an explicitly registered key
// wins regardless of registration order. Recursive struct types are rejected
// with an error.
//
// Environment variables use the upper-cased application name as a prefix and
// the dotted TOML key with dots replaced by underscores, so server.addr reads
// APP_SERVER_ADDR. Slices use comma-separated values, for example
// APP_CORS_ORIGINS=http://a,http://b. Environment variables and flags share the
// same slice syntax: elements are split with CSV rules, so quotes protect
// commas and empty elements are preserved. Maps use comma-separated key=value
// pairs, for example APP_LABELS=env=prod,tier=web. JSON arrays and objects are
// also accepted for any slice or map, including composite values, and allow
// commas in values; trailing data after the JSON value is rejected.
// Environment values are read once by Load; changing the environment afterwards
// does not affect the loader.
//
// IsExplicit reports whether a key came from a flag, an environment variable,
// or the config file rather than only from a default. Use it when a default
// depends on other settings:
//
//	if err := loader.Bind("dev-mode", "server.dev_mode", false, "enable dev mode"); err != nil {
//	    log.Fatal(err)
//	}
//	if err := loader.Load(); err != nil {
//	    log.Fatal(err)
//	}
//	if !loader.IsExplicit("server.dev_mode") {
//	    // apply a computed default
//	}
//
// The config file is selected by --config, then APP_CONFIG, then a file named
// after WithConfigName with the configured type's extension in .,
// /etc/myservice/, and $HOME/.config/myservice. Only the configured type is
// searched, so a stray config.json cannot replace config.toml. For YAML,
// config.yaml and config.yml are both accepted and config.yaml is preferred.
// An explicit file with an unrecognized extension is rejected, while an
// extensionless explicit file is read using the configured type.
//
// Load rejects an empty application name. WithStrict makes Load reject config
// file keys that were not registered, including a scalar or array value that
// shadows a registered nested key; fields for which Register skips the flag
// count as registered. WithRequireConfigFile makes a missing config file an
// error. A searched file is ignored only when it does not exist, so other stat
// errors, such as permission denied, are returned. Errors redact URL userinfo from
// config paths, so a DSN supplied through --config or APP_CONFIG does not leak
// its credentials. WithConfigFile sets an explicit path between APP_CONFIG and
// the search paths, and WithSearchPath appends to the search paths.
// WithShorthand assigns a one-character shorthand to a registered flag. Config
// file permission checks are enabled by default: before reading, Load rejects
// files that are readable or writable by group or other users and, on Unix,
// files not owned by the current user. On macOS, ACLs are inspected too, and a
// file with an ACL allow entry for a group or another user is rejected; when
// the ACLs cannot be inspected, the file is rejected.
// WithoutConfigFilePermissionCheck disables that check. ConfigPath reports the
// file that was read.
//
// Alternatively, pass a flag set the application already built with
// WithFlagSet.
//
// Unmarshal also reads environment variables for scalar fields, time.Time
// fields in RFC 3339 form, slices of scalar elements, and string-keyed maps
// with scalar values, including fields that have no flag and no default.
// Fields without an effective value keep the value they had in the target.
// Unmarshal rejects recursive struct types and unexported squashed pointer
// fields, which cannot be allocated through reflection, with an error instead
// of panicking.
package config
