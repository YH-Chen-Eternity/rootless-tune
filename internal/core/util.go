package core

import (
	"strconv"
	"strings"
)

func isFailureOutput(out string) bool {
	lower := strings.ToLower(out)
	return strings.Contains(lower, "failure") ||
		strings.Contains(lower, "exception") ||
		strings.Contains(lower, "error:") ||
		strings.Contains(lower, "denied") ||
		strings.Contains(lower, "not found")
}

func combine(out string, err error) string {
	var parts []string
	if s := strings.TrimSpace(out); s != "" {
		parts = append(parts, s)
	}
	if err != nil {
		s := strings.TrimSpace(err.Error())
		if s != "" && (len(parts) == 0 || !strings.Contains(parts[0], s)) {
			parts = append(parts, s)
		}
	}
	return trimMsg(parts...)
}

func trimMsg(parts ...string) string {
	var nonEmpty []string
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			nonEmpty = append(nonEmpty, p)
		}
	}
	msg := strings.Join(nonEmpty, "；")
	runes := []rune(msg)
	if len(runes) > 240 {
		msg = string(runes[:240]) + "…"
	}
	return msg
}

func appendMsg(existing, extra string) string {
	if existing == "" {
		return extra
	}
	if extra == "" {
		return existing
	}
	return trimMsg(existing, extra)
}

func lastNonEmptyLine(out string) string {
	lines := strings.Split(out, "\n")
	for i := len(lines) - 1; i >= 0; i-- {
		if s := strings.TrimSpace(lines[i]); s != "" {
			return trimMsg(s)
		}
	}
	return ""
}

// parseAvailableKB extracts the "Available" column from `df -k /data`.
func parseAvailableKB(out string) (int64, bool) {
	lines := strings.Split(out, "\n")
	for i := len(lines) - 1; i >= 0; i-- {
		line := strings.TrimSpace(lines[i])
		if line == "" {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 3 {
			continue
		}
		for j, f := range fields {
			if strings.HasSuffix(f, "%") && j >= 1 {
				// The field right before Use% is Available.
				if v, err := strconv.ParseInt(fields[j-1], 10, 64); err == nil {
					return v, true
				}
			}
		}
	}
	return 0, false
}
