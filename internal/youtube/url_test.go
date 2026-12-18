package youtube

import "testing"

func TestValidate(t *testing.T) {
	tests := []struct {
		name string
		input string
		valid bool
	}{
		{
			name: "youtube watch",
			input: "https://www.youtube.com/watch?v=abc123",
			valid: true,
		},
		{
			name: "youtube short",
			input: "https://www.youtube.com/shorts/abc123",
			valid: true,
		},
		{
			name: "youtube live",
			input: "https://www.youtube.com/live/abc123",
			valid: true,
		},
		{
			name: "short URL",
			input: "https://youtu.be/abc123",
			valid: true,
		},
		{
			name: "youtube music",
			input: "https://music.youtube.com/watch?v=abc123",
			valid: true,
		},
		{
			name: "HTTP rejected",
			input: "https://www.youtube.com/watch?v=abc123",
			valid: false,
		},
		{
			name: "fake domain rejected",
			input: "https://youtube.com.example.org/",
			valid: false,
		},
		{
			name: "other domain rejected",
			input: "https://example.com/",
			valid: false,
		},
		{
			name: "credentials rejected",
			input: "https://youtube.com@evil.example/",
			valid: false,
		},
		{
			name: "custom port rejected",
			input: "https://youtube.com:443/watch?v=abc123",
			valid: false,
		},
		{
			name: "empty URL rejected",
			input: "",
			valid: false,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := Validate(test.input)

			if test.valid && err != nil {
				t.Fatalf("expected valid URL, got error: %v", err)
			}

			if !test.valid && err == nil {
				t.Fatal("expected URL validation to fail")
			}
		})
	}
}
