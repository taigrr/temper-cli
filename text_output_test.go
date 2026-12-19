package main

import (
	"bytes"
	"errors"
	"io"
	"testing"
)

func TestTextOutputUnitsAndPrecision(t *testing.T) {
	tests := []struct {
		name    string
		celsius float64
		unit    string
		want    string
	}{
		{"freezing celsius", 0, "celsius", "0.00"},
		{"freezing fahrenheit", 0, "fahrenheit", "32.00"},
		{"absolute zero kelvin", -273.15, "kelvin", "0.00"},
		{"negative fahrenheit", -40, "fahrenheit", "-40.00"},
		{"celsius round down", 12.344, "celsius", "12.34"},
		{"celsius round up", 12.346, "celsius", "12.35"},
		{"negative round up", -12.346, "celsius", "-12.35"},
		{"fahrenheit fractional", 12.345, "fahrenheit", "54.22"},
		{"kelvin fractional", 12.346, "kelvin", "285.50"},
		{"empty unit defaults to celsius", 12.346, "", "12.35"},
		{"unknown unit defaults to celsius", 12.346, "unknown", "12.35"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			reading := NewReading("TEMPer 日本語 %s", tt.celsius)
			if got := FormatReadingString(reading, tt.unit); got != tt.want {
				t.Errorf("FormatReadingString = %q, want %q", got, tt.want)
			}
			var plain, labeled bytes.Buffer
			if err := FormatReading(&plain, reading, tt.unit); err != nil {
				t.Fatal(err)
			}
			if got, want := plain.String(), tt.want+"\n"; got != want {
				t.Errorf("plain output = %q, want %q", got, want)
			}
			if err := FormatLabeledReading(&labeled, reading, tt.unit); err != nil {
				t.Fatal(err)
			}
			if got, want := labeled.String(), reading.Device+": "+tt.want+"\n"; got != want {
				t.Errorf("labeled output = %q, want %q", got, want)
			}
		})
	}
}

func TestOutputPreservesWriterErrors(t *testing.T) {
	sentinel := errors.New("sensor output unavailable")
	reading := NewReading("sensor", 25)
	formatters := []struct {
		name  string
		write func(io.Writer) error
	}{
		{"plain", func(w io.Writer) error { return FormatReading(w, reading, "celsius") }},
		{"labeled", func(w io.Writer) error { return FormatLabeledReading(w, reading, "kelvin") }},
		{"json", func(w io.Writer) error { return FormatReadingsJSON(w, []Reading{reading}) }},
	}
	for _, formatter := range formatters {
		for _, accepted := range []int{0, 3} {
			name := "immediate failure"
			if accepted > 0 {
				name = "partial write"
			}
			t.Run(formatter.name+"/"+name, func(t *testing.T) {
				writer := &partialErrorWriter{accepted: accepted, err: sentinel}
				if err := formatter.write(writer); !errors.Is(err, sentinel) {
					t.Fatalf("error = %v, want original writer error %v", err, sentinel)
				}
				if writer.calls != 1 {
					t.Errorf("write calls = %d, want 1 (no retry after failure)", writer.calls)
				}
				if writer.written.Len() != accepted {
					t.Errorf("written bytes = %d, want %d", writer.written.Len(), accepted)
				}
			})
		}
	}
}

type partialErrorWriter struct {
	accepted int
	err      error
	calls    int
	written  bytes.Buffer
}

func (writer *partialErrorWriter) Write(data []byte) (int, error) {
	writer.calls++
	count := min(writer.accepted, len(data))
	writer.written.Write(data[:count])
	return count, writer.err
}
