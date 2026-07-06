package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"net/url"
	"os"
	"strings"
	"time"
)

// multiFlag collects repeatable --query k=v flags.
type multiFlag []string

func (m *multiFlag) String() string { return strings.Join(*m, ",") }
func (m *multiFlag) Set(v string) error {
	*m = append(*m, v)
	return nil
}
func (m multiFlag) values() url.Values {
	q := url.Values{}
	for _, kv := range m {
		if p := strings.SplitN(kv, "=", 2); len(p) == 2 {
			q.Add(p[0], p[1])
		}
	}
	return q
}

// popPositional pulls a leading non-flag argument (the <path>/<callId>) so
// commands accept "cmd <pos> --flags"; Go's flag pkg otherwise stops parsing
// at the first positional. Returns ("", args) when the first arg is a flag.
func popPositional(args []string) (string, []string) {
	if len(args) > 0 && !strings.HasPrefix(args[0], "-") {
		return args[0], args[1:]
	}
	return "", args
}

func cmdToken(args []string) error {
	fs := flag.NewFlagSet("token", flag.ExitOnError)
	var cfg Config
	registerGlobalFlags(fs, &cfg)
	_ = fs.Parse(args)
	tok, err := GenerateToken(cfg)
	if err != nil {
		return err
	}
	fmt.Println(tok)
	return nil
}

func cmdGet(args []string) error {
	fs := flag.NewFlagSet("get", flag.ExitOnError)
	var cfg Config
	registerGlobalFlags(fs, &cfg)
	var queries multiFlag
	fs.Var(&queries, "query", "query param k=v (repeatable)")
	out := fs.String("out", "", "write response to file instead of stdout")
	path, rest := popPositional(args)
	_ = fs.Parse(rest)
	if path == "" {
		path = fs.Arg(0)
	}
	if path == "" {
		return fmt.Errorf("usage: get <path> [--query k=v ...] [--out file]")
	}
	c, err := NewClient(cfg)
	if err != nil {
		return err
	}
	body, err := c.GetRaw(path, queries.values())
	if err != nil {
		return err
	}
	return writeOut(prettyJSON(body), *out)
}

// cmdList handles call-history / ticket / contact. timeParam!="" enables the
// --from/--to/--days time-range filter (call-history uses "time").
func cmdList(args []string, path, timeParam string) error {
	fs := flag.NewFlagSet("list", flag.ExitOnError)
	var cfg Config
	registerGlobalFlags(fs, &cfg)
	var queries multiFlag
	fs.Var(&queries, "query", "extra query param k=v (repeatable)")
	limit := fs.Int("limit", 20, "page size")
	all := fs.Bool("all", false, "fetch ALL rows via search_after cursor (bypasses 10000 cap)")
	max := fs.Int("max", 0, "with --all: stop after N records (0 = unlimited)")
	schema := fs.Bool("schema", false, "print field schema summary instead of raw rows")
	out := fs.String("out", "", "write JSON rows to file")
	from := fs.Int64("from", 0, "start time (epoch ms)")
	to := fs.Int64("to", 0, "end time (epoch ms)")
	fromDate := fs.String("from-date", "", "start date YYYY-MM-DD (Asia/Ho_Chi_Minh)")
	toDate := fs.String("to-date", "", "end date YYYY-MM-DD (Asia/Ho_Chi_Minh)")
	days := fs.Int("days", 0, "shortcut: last N days")
	_ = fs.Parse(args)

	q := queries.values()
	q.Set("limit", fmt.Sprintf("%d", *limit))

	if timeParam != "" {
		start, end, err := resolveRange(*from, *to, *fromDate, *toDate, *days)
		if err != nil {
			return err
		}
		if start > 0 && end > 0 {
			q.Set(timeParam, fmt.Sprintf("%d-%d", start, end))
		}
	} else if *from != 0 || *days != 0 || *fromDate != "" {
		fmt.Fprintf(os.Stderr, "note: time filters are ignored for %s; use --query for filters\n", path)
	}

	c, err := NewClient(cfg)
	if err != nil {
		return err
	}
	var rows []json.RawMessage
	var total int
	if *all {
		rows, total, err = c.FetchAllCursor(path, q, *max)
	} else {
		rows, total, err = c.FetchPaged(path, q, false)
	}
	if err != nil {
		return err
	}
	fmt.Fprintf(os.Stderr, "fetched %d row(s), totalCount reported=%d\n", len(rows), total)

	if *schema {
		return writeOut([]byte(summarizeSchema(rows)), *out)
	}
	result, _ := json.MarshalIndent(map[string]interface{}{
		"fetched": len(rows), "totalCount": total, "rows": rows,
	}, "", "  ")
	return writeOut(result, *out)
}

func cmdRecording(args []string) error {
	fs := flag.NewFlagSet("recording", flag.ExitOnError)
	var cfg Config
	registerGlobalFlags(fs, &cfg)
	out := fs.String("out", "", "output file (default <callId> + ext from Content-Type)")
	callID, rest := popPositional(args)
	_ = fs.Parse(rest)
	if callID == "" {
		callID = fs.Arg(0)
	}
	if callID == "" {
		return fmt.Errorf("usage: recording <callId> [--out file]")
	}
	explicit := *out != ""
	file := *out
	if !explicit {
		file = callID + ".part"
	}
	c, err := NewClient(cfg)
	if err != nil {
		return err
	}
	f, err := os.Create(file)
	if err != nil {
		return err
	}
	q := url.Values{"callId": {callID}, "download": {"1"}}
	n, ct, err := c.Download("v1/recordfile/play", q, f)
	f.Close()
	if err != nil {
		_ = os.Remove(file)
		return err
	}
	// Stringee recordings are WAV; pick the real extension from Content-Type.
	if !explicit {
		final := callID + extFromContentType(ct)
		if err := os.Rename(file, final); err != nil {
			return err
		}
		file = final
	}
	fmt.Fprintf(os.Stderr, "saved %d bytes (%s) -> %s\n", n, ct, file)
	return nil
}

// extFromContentType maps an audio Content-Type to a file extension.
func extFromContentType(ct string) string {
	switch {
	case strings.Contains(ct, "wav"):
		return ".wav"
	case strings.Contains(ct, "mpeg"), strings.Contains(ct, "mp3"):
		return ".mp3"
	case strings.Contains(ct, "ogg"):
		return ".ogg"
	default:
		return ".bin"
	}
}

func resolveRange(from, to int64, fromDate, toDate string, days int) (int64, int64, error) {
	loc, _ := time.LoadLocation("Asia/Ho_Chi_Minh")
	start, end := from, to
	if days > 0 {
		now := time.Now()
		end = now.UnixMilli()
		start = now.AddDate(0, 0, -days).UnixMilli()
	}
	if fromDate != "" {
		t, err := time.ParseInLocation("2006-01-02", fromDate, loc)
		if err != nil {
			return 0, 0, fmt.Errorf("--from-date: %w", err)
		}
		start = t.UnixMilli()
	}
	if toDate != "" {
		t, err := time.ParseInLocation("2006-01-02", toDate, loc)
		if err != nil {
			return 0, 0, fmt.Errorf("--to-date: %w", err)
		}
		end = t.Add(24 * time.Hour).UnixMilli()
	}
	return start, end, nil
}

func prettyJSON(b []byte) []byte {
	var v interface{}
	if json.Unmarshal(b, &v) == nil {
		if pb, err := json.MarshalIndent(v, "", "  "); err == nil {
			return pb
		}
	}
	return b
}

func writeOut(b []byte, file string) error {
	if file != "" {
		if err := os.WriteFile(file, b, 0o644); err != nil {
			return err
		}
		fmt.Fprintf(os.Stderr, "wrote %d bytes to %s\n", len(b), file)
		return nil
	}
	fmt.Println(string(b))
	return nil
}
