package utils

import "testing"

// TestGenerateShortCode проверяет генерацию короткого кода
func TestGenerateShortCode(t *testing.T) {
	tests := []struct {
		name        string
		length      int
		expectError bool
	}{
		{
			name:        "normal length 6",
			length:      6,
			expectError: false,
		},
		{
			name:        "short length 4",
			length:      4,
			expectError: false,
		},
		{
			name:        "zero length",
			length:      0,
			expectError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			code, err := GenerateShortCode(tt.length)

			if tt.expectError && err == nil {
				t.Errorf("Expected error, got nil")
			}

			if !tt.expectError && err != nil {
				t.Errorf("Unexpected error: %v", err)
			}

			if !tt.expectError {
				if len(code) != tt.length {
					t.Errorf("Expected length %d, got %d", tt.length, len(code))
				}

				for _, char := range code {
					if !isValidChar(char) {
						t.Errorf("Invalid character in code: %c", char)
					}
				}
			}
		})
	}
}

// TestGenerateShortCodeUniqueness проверяет уникальность генерируемых кодов
func TestGenerateShortCodeUniquenss(t *testing.T) {
	codes := make(map[string]bool)
	iterations := 10000

	for i := 0; i < iterations; i++ {
		code, err := GenerateShortCode(6)
		if err != nil {
			t.Fatalf("Failed to generate code: %v", err)
		}

		if codes[code] {
			t.Errorf("Duplicate code genrated: %s", code)
		}
		codes[code] = true
	}

	if len(codes) < iterations-100 {
		t.Errorf("Too many collisions: generated %d unique codes out of %d", len(codes), iterations)
	}
}

func isValidChar(char rune) bool {
	return (char >= '0' && char <= '9') ||
		(char >= 'A' && char <= 'Z') ||
		(char >= 'a' && char <= 'z')
}

func BenchmarkGenerateShortCode(b *testing.B) {
	for i := 0; i < b.N; i++ {
		_, err := GenerateShortCode(6)
		if err != nil {
			b.Fatalf("Failed to generate code: %v", err)
		}
	}
}

func BenchmarkGenerateShortCodeParallel(b *testing.B) {
	b.RunParallel(func(p *testing.PB) {
		for p.Next() {
			_, err := GenerateShortCode(6)
			if err != nil {
				b.Fatalf("Failed to generate code: %v", err)
			}
		}
	})
}

func TestGenerateShortCodeConcurrency(t *testing.T) {
	const goroutines = 100
	const codesPerGoroutine = 100

	codes := make(chan string, goroutines*codesPerGoroutine)
	errChan := make(chan error, goroutines)

	for i := 0; i < goroutines; i++ {
		go func() {
			for j := 0; j < codesPerGoroutine; j++ {
				code, err := GenerateShortCode(6)
				if err != nil {
					errChan <- err
					return
				}
				codes <- code
			}
		}()
	}

	codeMap := make(map[string]bool)
	for i := 0; i < goroutines*codesPerGoroutine; i++ {
		select {
		case err := <-errChan:
			t.Fatalf("Error generating code: %v", err)
		case code := <-codes:
			if codeMap[code] {
				t.Errorf("Duplicate code generated concurrently: %s", code)
			}
			codeMap[code] = true
		}
	}
}