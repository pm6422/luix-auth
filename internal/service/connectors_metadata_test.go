package service

import "testing"

func TestParseConnectorMetadata(t *testing.T) {
	tests := []struct {
		name     string
		raw      string
		wantLogo string
		wantDark string
	}{
		{
			name:     "empty input",
			raw:      "",
			wantLogo: "",
			wantDark: "",
		},
		{
			name:     "invalid json",
			raw:      "{not-json",
			wantLogo: "",
			wantDark: "",
		},
		{
			name:     "valid https and http urls trimmed",
			raw:      `{"logoUrl":"  https://cdn.example.com/light.svg ","darkLogoUrl":"http://cdn.example.com/dark.png"}`,
			wantLogo: "https://cdn.example.com/light.svg",
			wantDark: "http://cdn.example.com/dark.png",
		},
		{
			name:     "rejects unsafe schemes",
			raw:      `{"logoUrl":"javascript:alert(1)","darkLogoUrl":"data:image/svg+xml,<svg/>"}`,
			wantLogo: "",
			wantDark: "",
		},
		{
			name:     "rejects scheme without host",
			raw:      `{"logoUrl":"https:///no-host","darkLogoUrl":"/relative/path.svg"}`,
			wantLogo: "",
			wantDark: "",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			gotLogo, gotDark := parseConnectorMetadata(tc.raw)
			if gotLogo != tc.wantLogo || gotDark != tc.wantDark {
				t.Fatalf("parseConnectorMetadata(%q) = (%q, %q), want (%q, %q)", tc.raw, gotLogo, gotDark, tc.wantLogo, tc.wantDark)
			}
		})
	}
}
