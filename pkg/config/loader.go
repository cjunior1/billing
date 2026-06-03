// Package config provides a reflection-based environment variable loader
// that populates typed configuration structs from env vars using struct field tags.
package config

import (
	"fmt"
	"os"
	"reflect"
	"strconv"
	"strings"
	"time"
)

// Load reads environment variables into the fields of cfg using struct tags.
//
// Supported tags:
//   - env:"VAR_NAME"    — the environment variable name to read
//   - default:"value"   — value to use when the env var is absent
//   - required:"true"   — causes Load to return an error if the env var is absent and no default is set
//
// Supported field types: string, int, bool, time.Duration.
//
// Example:
//
//	type Config struct {
//	    Port    int    `env:"HTTP_PORT"  default:"8080"`
//	    NATSURL string `env:"NATS_URL"   required:"true"`
//	}
//
//	cfg := &Config{}
//	if err := config.Load(cfg); err != nil {
//	    log.Fatal(err)
//	}
func Load[T any](cfg *T) error {
	rv := reflect.ValueOf(cfg)
	if rv.Kind() != reflect.Ptr || rv.IsNil() {
		return fmt.Errorf("config: Load requires a non-nil pointer, got %T", cfg)
	}

	rv = rv.Elem()
	if rv.Kind() != reflect.Struct {
		return fmt.Errorf("config: Load requires a pointer to a struct, got pointer to %s", rv.Kind())
	}

	rt := rv.Type()

	var missing []string

	for i := range rt.NumField() {
		field := rt.Field(i)

		// Skip unexported fields.
		if !field.IsExported() {
			continue
		}

		envKey := field.Tag.Get("env")
		if envKey == "" {
			continue
		}

		defaultVal := field.Tag.Get("default")
		required := strings.EqualFold(field.Tag.Get("required"), "true")

		raw, present := os.LookupEnv(envKey)
		if !present || raw == "" {
			if defaultVal != "" {
				raw = defaultVal
			} else if required {
				missing = append(missing, envKey)
				continue
			} else {
				// Optional field with no default — leave at zero value.
				continue
			}
		}

		fv := rv.Field(i)
		if err := setField(fv, field.Type, envKey, raw); err != nil {
			return err
		}
	}

	if len(missing) > 0 {
		return fmt.Errorf("config: missing required environment variable(s): %s", strings.Join(missing, ", "))
	}

	return nil
}

// setField converts the raw string value and assigns it to the reflect.Value fv.
func setField(fv reflect.Value, ft reflect.Type, envKey, raw string) error {
	switch ft.Kind() {
	case reflect.String:
		fv.SetString(raw)

	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		// time.Duration is an int64 underneath — handle it specially.
		if ft == reflect.TypeOf(time.Duration(0)) {
			d, err := time.ParseDuration(raw)
			if err != nil {
				return fmt.Errorf("config: %s: invalid duration %q: %w", envKey, raw, err)
			}
			fv.SetInt(int64(d))
			return nil
		}

		n, err := strconv.ParseInt(raw, 10, ft.Bits())
		if err != nil {
			return fmt.Errorf("config: %s: invalid integer %q: %w", envKey, raw, err)
		}
		fv.SetInt(n)

	case reflect.Bool:
		b, err := strconv.ParseBool(raw)
		if err != nil {
			return fmt.Errorf("config: %s: invalid boolean %q: %w", envKey, raw, err)
		}
		fv.SetBool(b)

	default:
		return fmt.Errorf("config: %s: unsupported field type %s", envKey, ft.Kind())
	}

	return nil
}
