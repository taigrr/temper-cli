package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"math"
	"reflect"
	"testing"
)

func TestFormatReadingsJSONPreservesReadings(t *testing.T) {
	readings := []Reading{
		NewReading("sensor\"one\n\\USB", -40),
		NewReading("温度 <sensor>&", 23.125),
	}
	var output bytes.Buffer
	if err := FormatReadingsJSON(&output, readings); err != nil {
		t.Fatal(err)
	}
	var decoded []Reading
	if err := json.Unmarshal(output.Bytes(), &decoded); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}
	if !reflect.DeepEqual(decoded, readings) {
		t.Fatalf("decoded readings = %#v, want %#v", decoded, readings)
	}
}

func TestFormatReadingsJSONRejectsNonFiniteValues(t *testing.T) {
	for _, field := range []string{"celsius", "fahrenheit", "kelvin"} {
		for _, value := range []struct {
			name   string
			number float64
		}{{"NaN", math.NaN()}, {"positive infinity", math.Inf(1)}, {"negative infinity", math.Inf(-1)}} {
			t.Run(field+"/"+value.name, func(t *testing.T) {
				reading := NewReading("sensor", 25)
				switch field {
				case "celsius":
					reading.Celsius = value.number
				case "fahrenheit":
					reading.Fahrenheit = value.number
				case "kelvin":
					reading.Kelvin = value.number
				}
				var output bytes.Buffer
				err := FormatReadingsJSON(&output, []Reading{NewReading("valid", 20), reading})
				var unsupported *json.UnsupportedValueError
				if !errors.As(err, &unsupported) {
					t.Fatalf("error = %v, want json.UnsupportedValueError", err)
				}
				if output.Len() != 0 {
					t.Fatalf("wrote partial JSON on encoding failure: %q", output.String())
				}
			})
		}
	}
}
