package migrate

import "strings"

func migrationVersion(name string) string {
	return strings.TrimSuffix(name, ".sql")
}
