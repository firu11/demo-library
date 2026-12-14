package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"
	"text/tabwriter"

	"github.com/firu11/demo-library/internal/library"
)

// print writes v as JSON with --json, otherwise rows as an aligned table.
func (a *app) print(v any, header []string, rows ...[]string) error {
	if a.json {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		return enc.Encode(v)
	}

	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, strings.Join(header, "\t"))
	for _, row := range rows {
		fmt.Fprintln(w, strings.Join(row, "\t"))
	}
	return w.Flush()
}

var (
	authorHeader = []string{"ID", "NAME"}
	bookHeader   = []string{"ID", "TITLE", "YEAR", "AUTHORS"}
)

func authorRow(author library.Author) []string {
	return []string{strconv.FormatInt(author.ID, 10), author.Name}
}

func bookRow(book library.Book) []string {
	names := make([]string, len(book.Authors))
	for i, author := range book.Authors {
		names[i] = author.Name
	}
	return []string{strconv.FormatInt(book.ID, 10), book.Title, strconv.Itoa(book.Year), strings.Join(names, ", ")}
}

func parseID(s string) (int64, error) {
	id, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("invalid id %q", s)
	}
	return id, nil
}
