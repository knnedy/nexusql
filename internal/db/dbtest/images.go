package dbtest

import (
	"os"
	"strings"
)

// image is the container image named by env (e.g. NEXUSQL_TEST_POSTGRES=postgres:15-alpine), or def.
func image(env, def string) string {
	if v := os.Getenv(env); v != "" {
		return v
	}
	return def
}

// MariaDB reports whether the MySQL tests run on a MariaDB image, whose fixtures differ.
func MariaDB() bool { return strings.Contains(image("NEXUSQL_TEST_MYSQL", "mysql:8.4"), "mariadb") }
