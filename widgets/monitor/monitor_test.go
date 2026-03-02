package monitor

import (
	"reflect"
	"testing"
)

func TestParseSitesFromDelimitedText(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    []Site
		wantErr bool
	}{
		{
			name:  "New format - basic",
			input: "URL:https://google.com;Title:Google;IconName:brand-google;TimeoutSeconds:3",
			want: []Site{
				{URL: "https://google.com", Title: "Google", IconName: "brand-google", TimeoutSeconds: 3},
			},
		},
		{
			name:  "New format - multiple lines",
			input: "URL:https://google.com;Title:Google\nURL:https://github.com;Title:GitHub",
			want: []Site{
				{URL: "https://google.com", Title: "Google"},
				{URL: "https://github.com", Title: "GitHub"},
			},
		},
		{
			name:  "New format - extra colons in URL",
			input: "URL:https://google.com:443;Title:Google",
			want: []Site{
				{URL: "https://google.com:443", Title: "Google"},
			},
		},
		{
			name:  "New format - missing optional fields",
			input: "URL:https://google.com",
			want: []Site{
				{URL: "https://google.com", Title: "google.com"},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseSitesFromDelimitedText(tt.input)
			if (err != nil) != tt.wantErr {
				t.Errorf("parseSitesFromDelimitedText() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("parseSitesFromDelimitedText() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestFormatSitesToDelimitedText(t *testing.T) {
	tests := []struct {
		name  string
		sites []Site
		want  string
	}{
		{
			name: "Basic",
			sites: []Site{
				{URL: "https://google.com", Title: "Google", IconName: "brand-google", TimeoutSeconds: 3},
			},
			want: "URL:https://google.com;Title:Google;IconName:brand-google;TimeoutSeconds:3",
		},
		{
			name: "Inferred title is kept",
			sites: []Site{
				{URL: "https://google.com", Title: "google.com", IconName: ""},
			},
			want: "URL:https://google.com;Title:google.com",
		},
		{
			name: "Multiple sites",
			sites: []Site{
				{URL: "https://google.com", Title: "google.com"},
				{URL: "https://github.com", Title: "GitHub"},
			},
			want: "URL:https://google.com;Title:google.com\nURL:https://github.com;Title:GitHub",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := formatSitesToDelimitedText(tt.sites)
			if got != tt.want {
				t.Errorf("formatSitesToDelimitedText() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestRoundtrip(t *testing.T) {
	originalSites := []Site{
		{
			URL:            "https://google.com",
			Title:          "Google",
			IconName:       "brand-google",
			TimeoutSeconds: 3,
			CheckURL:       "https://google.com/health",
			ErrorURL:       "https://down.com",
			AllowInsecure:  true,
			BasicAuthUser:  "user",
			BasicAuthPass:  "pass",
			AltStatusCodes: []int{404, 500},
		},
		{
			URL:            "https://github.com",
			Title:          "GitHub",
			IconName:       "brand-github",
			TimeoutSeconds: 5,
		},
	}

	formatted := formatSitesToDelimitedText(originalSites)
	parsed, err := parseSitesFromDelimitedText(formatted)
	if err != nil {
		t.Fatalf("Failed to parse formatted text: %v\nFormatted content: %q", err, formatted)
	}

	if len(originalSites) != len(parsed) {
		t.Fatalf("Length mismatch: got %d, want %d", len(parsed), len(originalSites))
	}

	for i := range originalSites {
		if !reflect.DeepEqual(originalSites[i], parsed[i]) {
			t.Errorf("Mismatch at index %d.\nWant: %+v\nGot:  %+v", i, originalSites[i], parsed[i])
		}
	}
}

func TestParseSitesWithWhitespace(t *testing.T) {
	input := " URL:https://google.com ; Title: Google ; IconName: brand-google ; TimeoutSeconds: 3 "
	want := []Site{
		{URL: "https://google.com", Title: "Google", IconName: "brand-google", TimeoutSeconds: 3},
	}
	got, err := parseSitesFromDelimitedText(input)
	if err != nil {
		t.Fatalf("Failed to parse: %v", err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestParseSitesWithAltStatusCodesWhitespace(t *testing.T) {
	input := "URL:https://google.com;AltStatusCodes: 404 , 500 "
	want := []Site{
		{URL: "https://google.com", Title: "google.com", AltStatusCodes: []int{404, 500}},
	}
	got, err := parseSitesFromDelimitedText(input)
	if err != nil {
		t.Fatalf("Failed to parse: %v", err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}
