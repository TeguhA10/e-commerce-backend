package config

import (
	"os"
	"strconv"
)

func getEnvInt(
	key string,
	defaultValue int,
) int {

	value := os.Getenv(key)

	if value == "" {
		return defaultValue
	}

	result, err := strconv.Atoi(value)

	if err != nil {
		return defaultValue
	}

	return result
}
