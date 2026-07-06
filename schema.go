package main

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"
)

type fieldInfo struct {
	Name    string
	Type    string
	Present int    // how many rows contained this key
	Sample  string // first non-empty sample value
}

// summarizeSchema scans rows and reports each top-level field with its inferred
// type, presence count, and a sample value — to verify the real output shape.
func summarizeSchema(rows []json.RawMessage) string {
	fields := map[string]*fieldInfo{}
	for _, r := range rows {
		var obj map[string]json.RawMessage
		if err := json.Unmarshal(r, &obj); err != nil {
			continue
		}
		for k, v := range obj {
			fi := fields[k]
			if fi == nil {
				fi = &fieldInfo{Name: k}
				fields[k] = fi
			}
			fi.Present++
			t := jsonType(v)
			if fi.Type == "" {
				fi.Type = t
			} else if fi.Type != t && t != "null" {
				if !strings.Contains(fi.Type, t) {
					fi.Type += "|" + t
				}
			}
			if fi.Sample == "" {
				if s := sampleValue(v); s != "" && s != "null" {
					fi.Sample = s
				}
			}
		}
	}
	names := make([]string, 0, len(fields))
	for k := range fields {
		names = append(names, k)
	}
	sort.Strings(names)

	var b strings.Builder
	fmt.Fprintf(&b, "Schema: %d field(s) across %d row(s)\n", len(names), len(rows))
	fmt.Fprintf(&b, "%-34s %-16s %-7s %s\n", "FIELD", "TYPE", "PRESENT", "SAMPLE")
	for _, n := range names {
		fi := fields[n]
		fmt.Fprintf(&b, "%-34s %-16s %-7s %s\n", n, fi.Type, fmt.Sprintf("%d/%d", fi.Present, len(rows)), truncate(fi.Sample, 60))
	}
	return b.String()
}

func jsonType(v json.RawMessage) string {
	s := strings.TrimSpace(string(v))
	if s == "" || s == "null" {
		return "null"
	}
	switch s[0] {
	case '{':
		return "object"
	case '[':
		return "array"
	case '"':
		return "string"
	case 't', 'f':
		return "bool"
	default:
		return "number"
	}
}

func sampleValue(v json.RawMessage) string {
	s := strings.TrimSpace(string(v))
	s = strings.Trim(s, "\"")
	return strings.ReplaceAll(s, "\n", " ")
}
