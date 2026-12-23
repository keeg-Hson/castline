package netinfo

// Fixture-oriented parser; does not open system files.
import "strings"

func Fields(line string) []string { return strings.Fields(line) }
