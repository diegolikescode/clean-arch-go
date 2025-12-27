/*
Package config // TODO
*/
package config

import (
	"fmt"
	"os"
)

func getEnvOrDie(key string) string {
	value := os.Getenv(key)

	if value == "" {
		err := fmt.Errorf("missing environment variable %s", key)
		panic(err)
	}

	return value
}
