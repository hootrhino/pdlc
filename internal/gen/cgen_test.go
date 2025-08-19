package gen

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hootrhino/pdlc/internal/pdl"
)

func TestGenerateC(t *testing.T) {
	// Create a temporary directory
	tempDir := t.TempDir()

	// Create a test protocol
	protocol := &pdl.Protocol{
		Endian: pdl.EndianBE,
		Structs: []*pdl.Struct{
			{
				Name: "TestStruct",
				Fields: []pdl.Field{
					&pdl.BasicField{
						Name: "field1",
						Type: pdl.TypeU8,
					},
					&pdl.BasicField{
						Name: "field2",
						Type: pdl.TypeU16,
					},
				},
			},
		},
	}

	// Generate C code
	err := GenerateC(protocol, tempDir)
	if err != nil {
		t.Fatalf("GenerateC() error = %v", err)
	}

	// Check if the output file exists
	outputPath := filepath.Join(tempDir, "c", "protocol.h")
	if _, err := os.Stat(outputPath); os.IsNotExist(err) {
		t.Fatalf("Output file not created: %s", outputPath)
	}

	// Read the generated file and check content
	content, err := os.ReadFile(outputPath)
	if err != nil {
		t.Fatalf("Failed to read output file: %v", err)
	}

	contentStr := string(content)

	// Check for header guard
	if !contains(contentStr, "#ifndef PROTOCOL_H") || !contains(contentStr, "#define PROTOCOL_H") {
		t.Error("Header guard missing")
	}

	// Check for endian definitions
	if !contains(contentStr, "#define PDL_BIG_ENDIAN 1") {
		t.Error("Big endian definition missing")
	}

	// Check for struct definition
	if !contains(contentStr, "struct TestStruct") {
		t.Error("Struct definition missing")
	}

	// Check for fields
	if !contains(contentStr, "uint8_t field1;") || !contains(contentStr, "uint16_t field2;") {
		t.Error("Struct fields missing or incorrect")
	}
}

func contains(s, substr string) bool {
	return strings.Contains(s, substr)
}
