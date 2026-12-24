// Package config reads a service's settings from its environment, once, at startup.
package config

import (
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"time"
)

// Config is everything a Pulse service reads from its environment.
type Config struct {
	Service         string // identity, monitor, billing
	Env             string // dev or prod
	HTTPAddr        string
	DatabaseURL     string
	MigrateURL      string
	IdentityURL     string
	SigningKey      string
	JWKSURL         string
	LogLevel        slog.Level
	ShutdownTimeout time.Duration
}

// A Need is something a service can't start without in prod.
type Need int

// iota is a special identifier used in constant declarations to create a sequence of related values. Each time iota is used in a new constant declaration, it resets to 0 and increments by 1 for each subsequent constant in that block. In this case, it is used to define the Need constants, where Database is assigned the value 0 and Identity is assigned the value 1.
const (
	Database Need = iota // its own Postgres database
	Migrate
	Identity // the identity service
	Signing
	JWKS
)

// Load reads one service's config through getenv. On a laptop everything has a default,
// and in prod what the service needs must be set.
// needs here is a variadic parameter that allows to pass zero or more Need values to the Load function. It is used to specify which dependencies are required for the service to start in production. If a required dependency is not set in the environment, Load will return an error. Inside load function needs behaves like a slice of Need values, allowing the function to iterate over them and check if the necessary dependencies are provided in the environment variables.
func Load(service, addr string, getenv func(string) string, needs ...Need) (Config, error) {
	c := Config{
		Service:     service,
		Env:         or(getenv("PULSE_ENV"), "dev"),
		HTTPAddr:    or(getenv("HTTP_ADDR"), addr),
		DatabaseURL: getenv("DATABASE_URL"),
		MigrateURL:  getenv("MIGRATE_URL"),
		IdentityURL: getenv("IDENTITY_URL"),
		SigningKey:  getenv("TOKEN_SIGNING_KEY"),
		JWKSURL:     getenv("JWKS_URL"),
	}
	var errs []error
	if err := c.LogLevel.UnmarshalText([]byte(or(getenv("LOG_LEVEL"), "info"))); err != nil {
		errs = append(errs, fmt.Errorf("LOG_LEVEL: %w", err))
	}
	d, err := time.ParseDuration(or(getenv("SHUTDOWN_TIMEOUT"), "10s"))
	if err != nil {
		errs = append(errs, fmt.Errorf("SHUTDOWN_TIMEOUT: %w", err))
	}
	c.ShutdownTimeout = d
	switch c.Env {
	case "dev":
		c.DatabaseURL = or(c.DatabaseURL, devURL(service, "app"))
		c.MigrateURL = or(c.MigrateURL, devURL(service, "owner"))
		c.IdentityURL = or(c.IdentityURL, "http://localhost:8081")
		c.JWKSURL = or(c.JWKSURL, "http://localhost:8081/.well-known/jwks.json")
	case "prod":
		if c.DatabaseURL == "" && slices.Contains(needs, Database) {
			errs = append(errs, errors.New("DATABASE_URL is required in prod"))
		}
		if c.MigrateURL == "" && slices.Contains(needs, Migrate) {
			errs = append(errs, errors.New("MIGRATE_URL is required in prod"))
		}
		if c.IdentityURL == "" && slices.Contains(needs, Identity) {
			errs = append(errs, errors.New("IDENTITY_URL is required in prod"))
		}
		if c.SigningKey == "" && slices.Contains(needs, Signing) {
			errs = append(errs, errors.New("TOKEN_SIGNING_KEY is required in prod"))
		}
		if c.JWKSURL == "" && slices.Contains(needs, JWKS) {
			errs = append(errs, errors.New("JWKS_URL is required in prod"))
		}
	default:
		errs = append(errs, fmt.Errorf("PULSE_ENV: %q is not dev or prod", c.Env))
	}
	return c, errors.Join(errs...)
}

// devURL is a service's database in the Compose postgres, as one of its 2 roles
// On a laptop, a role's pass word is its name
func devURL(service, role string) string {
	name := service + "_" + role
	return "postgres://" + name + ":" + name + "@localhost:5432/" + service
}

// or returns v, or def when v is empty.
func or(v, def string) string {
	if v == "" {
		return def
	}
	return v
}
