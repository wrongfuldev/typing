package typing

import (
	"encoding/json"
	"testing"
)

func TestSizeString(t *testing.T) {
	tests := []struct {
		name string
		size Size
		want string
	}{
		{
			name: "bytes",
			size: Size(512),
			want: "512B",
		},
		{
			name: "1KB",
			size: Size(1024),
			want: "1KB",
		},
		{
			name: "1.5KB",
			size: Size(1536),
			want: "1.5KB",
		},
		{
			name: "1MB",
			size: Size(1 * MB),
			want: "1MB",
		},
		{
			name: "1.25MB",
			size: Size(1.25 * float64(MB)),
			want: "1.25MB",
		},
		{
			name: "GB",
			size: Size(5 * GB),
			want: "5GB",
		},
		{
			name: "TB",
			size: Size(3 * TB),
			want: "3TB",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.size.String()
			if got != tt.want {
				t.Fatalf("unexpected string: got=%q want=%q", got, tt.want)
			}
		})
	}
}

func TestSizeFormat(t *testing.T) {
	s := Size(1536)

	if got := s.Format(1, " ", true); got != "1.5 KB" {
		t.Fatalf("unexpected format: %s", got)
	}

	if got := s.Format(0, "", false); got != "2kb" {
		t.Fatalf("unexpected format: %s", got)
	}
}

func TestParse(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    Size
		wantErr bool
	}{
		// ---------- valid ----------
		{
			name:  "bytes",
			input: "1024",
			want:  Size(1024),
		},
		{
			name:  "bytes with B",
			input: "1024B",
			want:  Size(1024),
		},
		{
			name:  "KB",
			input: "1KB",
			want:  Size(1 * KB),
		},
		{
			name:  "kb lower",
			input: "1kb",
			want:  Size(1 * KB),
		},
		{
			name:  "MB",
			input: "2MB",
			want:  Size(2 * MB),
		},
		{
			name:  "float MB",
			input: "1.5MB",
			want:  Size(1.5 * float64(MB)),
		},
		{
			name:  "GB with space",
			input: " 10 GB ",
			want:  Size(10 * GB),
		},

		// ---------- invalid ----------
		{
			name:    "empty",
			input:   "",
			wantErr: true,
		},
		{
			name:    "invalid string",
			input:   "abc",
			wantErr: true,
		},
		{
			name:    "invalid unit",
			input:   "10XB",
			wantErr: true,
		},
		{
			name:    "double dot",
			input:   "1.2.3MB",
			wantErr: true,
		},
		{
			name:    "only unit",
			input:   "MB",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseSize(tt.input)

			if tt.wantErr {
				if err == nil {
					t.Fatalf("expected error, got value=%v", got)
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if got != tt.want {
				t.Fatalf("unexpected value: got=%v want=%v", got, tt.want)
			}
		})
	}
}

func TestSizeUnmarshalJSON(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    Size
		wantErr bool
	}{
		// ---------- string ----------
		{
			name:  "string bytes",
			input: `"1024"`,
			want:  Size(1024),
		},
		{
			name:  "string KB",
			input: `"1KB"`,
			want:  Size(1024),
		},
		{
			name:  "string MB",
			input: `"2MB"`,
			want:  Size(2 * MB),
		},
		{
			name:  "string float MB",
			input: `"1.5MB"`,
			want:  Size(1.5 * float64(MB)),
		},
		{
			name:  "string GB lower",
			input: `"1gb"`,
			want:  Size(GB),
		},

		// ---------- number ----------
		{
			name:  "number int",
			input: `1024`,
			want:  Size(1024),
		},
		{
			name:  "number float",
			input: `1024.5`,
			want:  Size(1025), // round
		},

		// ---------- special ----------
		{
			name:  "null",
			input: `null`,
			want:  Size(0),
		},
		{
			name:  "string with spaces",
			input: `"  10 MB  "`,
			want:  Size(10 * MB),
		},

		// ---------- error ----------
		{
			name:    "invalid string",
			input:   `"abc"`,
			wantErr: true,
		},
		{
			name:    "invalid unit",
			input:   `"10XB"`,
			wantErr: true,
		},
		{
			name:    "object",
			input:   `{}`,
			wantErr: true,
		},
		{
			name:    "array",
			input:   `[]`,
			wantErr: true,
		},
		{
			name:    "invalid json",
			input:   `not-json`,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var s Size
			err := json.Unmarshal([]byte(tt.input), &s)

			if tt.wantErr {
				if err == nil {
					t.Fatalf("expected error, got nil, value=%v", s)
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if s != tt.want {
				t.Fatalf("unexpected value: got=%v want=%v", s, tt.want)
			}
		})
	}
}

func TestSizeMarshalJSON(t *testing.T) {
	s := Size(10 * MB)
	b, err := json.Marshal(s)
	if err != nil {
		t.Fatal(err)
	}

	if string(b) != `"10MB"` {
		t.Fatalf("unexpected json: %s", b)
	}
}
