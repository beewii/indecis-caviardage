//go:build js

package main

import (
	"context"
	"path/filepath"
	"strings"
	"testing"

	"github.com/bornholm/go-anon/pkg/docprocessor"
)

// TestDemoRoundTrip opens each demo document with go-anon's walker under
// GOOS=js, as the page does, replaces a passage, saves the document and
// opens it again. It needs no model: it covers what the js build changes
// in the libraries, such as pdfcpu's configuration, which panicked there.
func TestDemoRoundTrip(t *testing.T) {
	demos := map[string]string{
		".docx": "compte-rendu.docx",
		".odt":  "compte-rendu.odt",
		".pdf":  "compte-rendu.pdf",
		".xlsx": "clients.xlsx",
	}
	for ext, open := range walkers {
		t.Run(strings.TrimPrefix(ext, "."), func(t *testing.T) {
			name, ok := demos[ext]
			if !ok {
				t.Fatalf("no demo document for %s", ext)
			}
			walker, err := open(filepath.Join("demo", name))
			if err != nil {
				t.Fatal(err)
			}
			replaced := ""
			if err := walker.Walk(func(seg docprocessor.Segment) error {
				if replaced == "" && strings.TrimSpace(seg.Text) != "" {
					replaced = seg.Text
					seg.Replace("██████")
				}
				return nil
			}); err != nil {
				t.Fatal(err)
			}
			if replaced == "" {
				t.Fatal("no text read")
			}
			out := filepath.Join(t.TempDir(), "out"+ext)
			if err := walker.(docprocessor.Saver).SaveTo(context.Background(), out); err != nil {
				t.Fatal(err)
			}
			again, err := open(out)
			if err != nil {
				t.Fatal(err)
			}
			n := 0
			if err := again.Walk(func(seg docprocessor.Segment) error {
				if strings.TrimSpace(seg.Text) != "" {
					n++
				}
				return nil
			}); err != nil {
				t.Fatal(err)
			}
			if n == 0 {
				t.Fatal("no text read back from the saved document")
			}
		})
	}
}
