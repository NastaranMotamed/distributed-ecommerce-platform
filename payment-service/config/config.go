// Package config preserves the legacy import path for payment configuration.
package config

import internalconfig "payment-service/internal/config"

type Config = internalconfig.Config

func LoadConfig() (Config, error) { return internalconfig.LoadConfig() }
