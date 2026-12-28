package recipients

import (
	"bufio"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
)

// Recipient represents a single email target and its template variables.
type Recipient struct {
	Email string
	Name  string
	Vars  map[string]string
}

// Load reads recipients from a plain email list or CSV file, skipping blank lines and # comments.
func Load(path string) ([]Recipient, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("open recipients file %q: %w", path, err)
	}
	list, err := Parse(string(data))
	if err != nil {
		if strings.HasPrefix(err.Error(), "no recipients found") {
			return nil, fmt.Errorf("no recipients found in %q", path)
		}
		return nil, err
	}
	return list, nil
}

// Parse reads recipients from plain lines or CSV text, skipping blank lines and # comments.
func Parse(content string) ([]Recipient, error) {
	var lines []string
	scanner := bufio.NewScanner(strings.NewReader(content))
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		lines = append(lines, line)
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("read recipients: %w", err)
	}
	if len(lines) == 0 {
		return nil, errors.New("no recipients found")
	}

	if strings.Contains(lines[0], ",") {
		return parseCSV(strings.Join(lines, "\n"))
	}
	return parsePlainLines(lines)
}

func parsePlainLines(lines []string) ([]Recipient, error) {
	out := make([]Recipient, 0, len(lines))
	for i, line := range lines {
		if !looksLikeEmail(line) {
			return nil, fmt.Errorf("line %d: invalid email %q", i+1, line)
		}
		out = append(out, Recipient{
			Email: line,
			Vars:  map[string]string{},
		})
	}
	return out, nil
}

func parseCSV(content string) ([]Recipient, error) {
	r := csv.NewReader(strings.NewReader(content))
	r.TrimLeadingSpace = true

	var rows [][]string
	for {
		rec, err := r.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("parse recipients csv: %w", err)
		}
		rows = append(rows, rec)
	}
	if len(rows) == 0 {
		return nil, errors.New("recipients csv is empty")
	}

	headers := []string{"email", "name"}
	start := 0
	if strings.EqualFold(strings.TrimSpace(rows[0][0]), "email") {
		headers = make([]string, len(rows[0]))
		for i, h := range rows[0] {
			headers[i] = strings.ToLower(strings.TrimSpace(h))
		}
		start = 1
	}

	out := make([]Recipient, 0, len(rows)-start)
	for idx := start; idx < len(rows); idx++ {
		row := rows[idx]
		if len(row) == 0 {
			continue
		}
		email := strings.TrimSpace(row[0])
		if !looksLikeEmail(email) {
			return nil, fmt.Errorf("csv row %d: invalid email %q", idx+1, email)
		}
		vars := make(map[string]string, len(row))
		var name string
		for col, val := range row {
			val = strings.TrimSpace(val)
			key := fmt.Sprintf("col_%d", col)
			if col < len(headers) && headers[col] != "" {
				key = headers[col]
			}
			vars[key] = val
			if key == "name" {
				name = val
			}
		}
		out = append(out, Recipient{
			Email: email,
			Name:  name,
			Vars:  vars,
		})
	}
	if len(out) == 0 {
		return nil, errors.New("no recipient rows found in csv")
	}
	return out, nil
}

func looksLikeEmail(s string) bool {
	at := strings.IndexByte(s, '@')
	return at > 0 && at < len(s)-1 && !strings.ContainsAny(s, " \t\r\n")
}
