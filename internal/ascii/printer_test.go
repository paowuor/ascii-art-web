package ascii

import (
	"strings"
	"testing"
)

func TestGenerate(t *testing.T) {

	bannerPath := "../../banners/standard.txt"
	bannerPath = "../../banners/shadow.txt"
	bannerPath = "../../banners/thinkertoy.txt"
	
	tests := []struct {
		name    string
		input   string
		wantErr bool
	}{
		{
			name:    "Simple Word",
			input:   "Hello",
			wantErr: false,
		},
		{
			name:    "Empty String",
			input:   "",
			wantErr: false,
		},
		{
			name:    "Newlines Only",
			input:   "\n\n",
			wantErr: false,
		},
	}

	for _, tt := range tests {

		t.Run(tt.name, func(t *testing.T) {

			got, err := Generate(tt.input, bannerPath)

			// Check error expectation
			if (err != nil) != tt.wantErr {
				t.Errorf("Generate() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			// Skip further checks if there was an error
			if err != nil {
				return
			}

			// Check ASCII art height for simple single-line input
			if tt.input != "" && !strings.Contains(tt.input, "\n") {

				lines := strings.Split(
					strings.TrimSuffix(got, "\n"),
					"\n",
				)

				if len(lines) != Height {
					t.Errorf(
						"Generate() got %v lines, want %v",
						len(lines),
						Height,
					)
				}
			}
		})
	}
}