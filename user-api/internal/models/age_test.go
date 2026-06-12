package models

import "testing"

func TestCalculateAge(t *testing.T) {
	tests := []struct {
		name string
		dob  string
		now  string
		want int
	}{
		{
			name: "birthday is today",
			dob:  "1990-06-12",
			now:  "2026-06-12",
			want: 36,
		},
		{
			name: "birthday already passed this year",
			dob:  "1990-05-10",
			now:  "2026-06-12",
			want: 36,
		},
		{
			name: "birthday has not occurred yet this year",
			dob:  "1990-12-25",
			now:  "2026-06-12",
			want: 35,
		},
		{
			name: "birthday is one day away",
			dob:  "1990-06-13",
			now:  "2026-06-12",
			want: 35,
		},
		{
			name: "born earlier this year",
			dob:  "2026-01-01",
			now:  "2026-06-12",
			want: 0,
		},
		{
			name: "leap day birthday",
			dob:  "2000-02-29",
			now:  "2026-06-12",
			want: 26,
		},
		{
			name: "same month, same day, different year boundary",
			dob:  "1999-06-12",
			now:  "2026-06-11",
			want: 26,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dob, err := ParseDob(tt.dob)
			if err != nil {
				t.Fatalf("failed to parse dob %q: %v", tt.dob, err)
			}

			now, err := ParseDob(tt.now)
			if err != nil {
				t.Fatalf("failed to parse now %q: %v", tt.now, err)
			}

			got := CalculateAge(dob, now)
			if got != tt.want {
				t.Errorf("CalculateAge(%s, %s) = %d; want %d", tt.dob, tt.now, got, tt.want)
			}
		})
	}
}

func TestFormatAndParseDob(t *testing.T) {
	original := "1990-05-10"

	parsed, err := ParseDob(original)
	if err != nil {
		t.Fatalf("ParseDob returned error: %v", err)
	}

	formatted := FormatDob(parsed)
	if formatted != original {
		t.Errorf("FormatDob(ParseDob(%q)) = %q; want %q", original, formatted, original)
	}
}
