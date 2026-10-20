package config

import (
	"errors"
	"fmt"
	"net"
	"net/url"
	"os"
	"reflect"
	"strconv"
	"strings"

	"github.com/spf13/viper"
)

// readConfig uses an isolated Viper instance so calls never retain old values.
// Explicit binding makes environment-only values available to Unmarshal.
func readConfig(path string, cfg any, defaults map[string]any) error {
	v := viper.New()
	v.SetConfigFile(path)
	v.SetConfigType("env")
	v.AutomaticEnv()
	v.AllowEmptyEnv(true) // An explicitly empty secret must not fall back to a file.
	for key, value := range defaults {
		v.SetDefault(key, value)
	}
	fields := reflect.TypeOf(cfg).Elem()
	for i := 0; i < fields.NumField(); i++ {
		key := fields.Field(i).Tag.Get("mapstructure")
		if err := v.BindEnv(key); err != nil {
			return fmt.Errorf("cannot bind %s", key)
		}
	}
	if err := v.ReadInConfig(); err != nil && !errors.Is(err, os.ErrNotExist) {
		// Parser errors can include input values, so never return the original error.
		return errors.New("cannot read configuration file; check its permissions and env syntax")
	}
	if err := v.Unmarshal(cfg); err != nil {
		return errors.New("invalid configuration value types; check environment variable formats")
	}
	return nil
}

func required(key, value string) error {
	if strings.TrimSpace(value) == "" {
		return fmt.Errorf("%s is required", key)
	}
	if strings.Contains(strings.ToLower(value), "replace_me") {
		return fmt.Errorf("%s must replace the example placeholder", key)
	}
	return nil
}

func port(key, value string) error {
	n, err := strconv.Atoi(value)
	if err != nil || n < 1 || n > 65535 {
		return fmt.Errorf("%s must be a port between 1 and 65535", key)
	}
	return nil
}

func endpoint(key, value string, schemes ...string) error {
	if err := required(key, value); err != nil {
		return err
	}
	u, err := url.Parse(value)
	if err != nil {
		return fmt.Errorf("%s must be a valid connection URL", key)
	}
	valid := false
	for _, scheme := range schemes {
		if u.Scheme == scheme {
			valid = true
		}
	}
	if !valid || u.Hostname() == "" || u.Fragment != "" {
		return fmt.Errorf("%s must be a valid connection URL with an allowed scheme and host", key)
	}
	if p := u.Port(); p != "" {
		if err := port(key, p); err != nil {
			return err
		}
	}
	if key == "DB_URL" && strings.Trim(u.Path, "/") == "" {
		return errors.New("DB_URL must include a database name")
	}
	return nil
}

func jwtSecret(value string) error {
	if err := required("JWT_SECRET", value); err != nil {
		return err
	}
	if len(value) < 32 {
		return errors.New("JWT_SECRET must contain at least 32 bytes")
	}
	return nil
}

func grpcAddress(value string) error {
	host, p, err := net.SplitHostPort(value)
	if err != nil || strings.TrimSpace(host) == "" {
		return errors.New("AUTH_GRPC_ADDRESS must be host:port")
	}
	return port("AUTH_GRPC_ADDRESS", p)
}
