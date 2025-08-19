package gen

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hootrhino/pdlc/internal/pdl"
)

// TestGenerateGo verifies basic Go code generation functionality
func TestGenerateGo(t *testing.T) {
	// Create a temporary output directory
	tempDir := t.TempDir()
	outputPath := filepath.Join(tempDir, "go", "proto")

	// Create a test protocol
	testProtocol := &pdl.Protocol{
		Endian: pdl.EndianBE,
		Structs: []*pdl.Struct{
			{
				Name: "TestStruct",
				Fields: []pdl.Field{
					&pdl.BasicField{
						Name: "ID",
						Type: pdl.TypeU16,
					},
					&pdl.BasicField{
						Name:      "Data",
						Type:      pdl.TypeBytes,
						LenExpr:   &pdl.IntExpr{Value: 4},
						ArrayExpr: &pdl.IntExpr{Value: 2},
					},
					&pdl.BitFieldContainer{
						Name: "Flags",
						Type: pdl.TypeBits8,
						SubFields: []*pdl.BitSubField{
							{Name: "Active", Width: 1, BitOffset: 0},
							{Name: "Mode", Width: 3, BitOffset: 1},
						},
					},
				},
			},
		},
	}

	// Generate Go code
	err := GenerateGo(testProtocol, tempDir)
	if err != nil {
		t.Fatalf("GenerateGo failed: %v", err)
	}

	// Verify output files exist
	expectedFile := filepath.Join(outputPath, "teststruct_gen.go")
	if _, err := os.Stat(expectedFile); os.IsNotExist(err) {
		t.Fatalf("Expected generated file not found: %s", expectedFile)
	}

	// Read generated content
	content, err := os.ReadFile(expectedFile)
	if err != nil {
		t.Fatalf("Failed to read generated file: %v", err)
	}
	fileContent := string(content)

	// Verify package declaration
	if !strings.Contains(fileContent, "package proto") {
		t.Error("Generated file missing package declaration")
	}

	// Verify struct definition
	if !strings.Contains(fileContent, "type TestStruct struct") {
		t.Error("Generated file missing TestStruct definition")
	}

	// Verify field declarations
	if !strings.Contains(fileContent, "ID uint16") {
		t.Error("Generated struct missing ID field")
	}
	if !strings.Contains(fileContent, "Data [][]uint8") {
		t.Error("Generated struct missing Data field")
	}
	if !strings.Contains(fileContent, "Flags uint8") {
		t.Error("Generated struct missing Flags field")
	}

	// Verify Encode method exists
	if !strings.Contains(fileContent, "func (s *TestStruct) Encode() ([]byte, error)") {
		t.Error("Generated file missing Encode method")
	}

	// Verify Decode method exists
	if !strings.Contains(fileContent, "func (s *TestStruct) Decode(data []byte) error") {
		t.Error("Generated file missing Decode method")
	}

	// Verify bitfield helpers
	if !strings.Contains(fileContent, "func (s *TestStruct) GetFlagsActive() uint8") {
		t.Error("Generated file missing GetFlagsActive helper")
	}
	if !strings.Contains(fileContent, "func (s *TestStruct) SetFlagsMode(value uint8)") {
		t.Error("Generated file missing SetFlagsMode helper")
	}
}

// TestGenerateGo_Endianness verifies endianness handling in generated code
func TestGenerateGo_Endianness(t *testing.T) {
	tempDir := t.TempDir()

	// Test little-endian protocol
	leProtocol := &pdl.Protocol{
		Endian: pdl.EndianLE,
		Structs: []*pdl.Struct{
			{
				Name: "LEStruct",
				Fields: []pdl.Field{
					&pdl.BasicField{Name: "Value", Type: pdl.TypeU32},
				},
			},
		},
	}

	if err := GenerateGo(leProtocol, tempDir); err != nil {
		t.Fatalf("Failed to generate LE code: %v", err)
	}

	leContent, err := os.ReadFile(filepath.Join(tempDir, "go", "proto", "lestruct_gen.go"))
	if err != nil {
		t.Fatalf("Failed to read LE file: %v", err)
	}

	// Verify little-endian encoding is used
	if !strings.Contains(string(leContent), "binary.LittleEndian.PutUint32") {
		t.Error("LE struct should use LittleEndian for encoding")
	}

	// Test big-endian protocol with field override
	beProtocol := &pdl.Protocol{
		Endian: pdl.EndianBE,
		Structs: []*pdl.Struct{
			{
				Name: "BEStruct",
				Fields: []pdl.Field{
					&pdl.BasicField{
						Name: "DefaultEndian",
						Type: pdl.TypeU16,
					},
					&pdl.BasicField{
						Name:   "OverrideEndian",
						Type:   pdl.TypeU16,
						Endian: pdl.EndianLE,
					},
				},
			},
		},
	}

	if err := GenerateGo(beProtocol, tempDir); err != nil {
		t.Fatalf("Failed to generate BE code: %v", err)
	}

	beContent, err := os.ReadFile(filepath.Join(tempDir, "go", "proto", "bestruct_gen.go"))
	if err != nil {
		t.Fatalf("Failed to read BE file: %v", err)
	}

	// Verify endianness override works
	if !strings.Contains(string(beContent), "binary.BigEndian.PutUint16") {
		t.Error("BE struct should use BigEndian for default encoding")
	}
	if !strings.Contains(string(beContent), "binary.LittleEndian.PutUint16") {
		t.Error("BE struct should allow LittleEndian override")
	}
}

// TestBitfieldHelpers verifies correct generation of bitfield accessors
func TestBitfieldHelpers(t *testing.T) {
	tempDir := t.TempDir()

	protocol := &pdl.Protocol{
		Endian: pdl.EndianBE,
		Structs: []*pdl.Struct{
			{
				Name: "BitfieldTest",
				Fields: []pdl.Field{
					&pdl.BitFieldContainer{
						Name: "Status",
						Type: pdl.TypeBits32,
						SubFields: []*pdl.BitSubField{
							{Name: "Ready", Width: 1, BitOffset: 0},
							{Name: "Errors", Width: 2, BitOffset: 1},
							{Name: "Mode", Width: 3, BitOffset: 3},
							{Name: "Reserved", Width: 26, BitOffset: 6},
						},
					},
				},
			},
		},
	}

	if err := GenerateGo(protocol, tempDir); err != nil {
		t.Fatalf("Code generation failed: %v", err)
	}

	content, err := os.ReadFile(filepath.Join(tempDir, "go", "proto", "bitfieldtest_gen.go"))
	if err != nil {
		t.Fatalf("Failed to read generated file: %v", err)
	}
	fileContent := string(content)

	// Verify getter implementations
	expectedGetReady := "return (s.Status >> 0) & 1"
	if !strings.Contains(fileContent, expectedGetReady) {
		t.Errorf("Expected Ready getter to contain: %q", expectedGetReady)
	}

	expectedGetErrors := "return (s.Status >> 1) & 3"
	if !strings.Contains(fileContent, expectedGetErrors) {
		t.Errorf("Expected Errors getter to contain: %q", expectedGetErrors)
	}

	expectedGetMode := "return (s.Status >> 3) & 7"
	if !strings.Contains(fileContent, expectedGetMode) {
		t.Errorf("Expected Mode getter to contain: %q", expectedGetMode)
	}

	// Verify setter implementations
	expectedSetMode := `s.Status &^= 7 << 3
	s.Status |= (value & 7) << 3`
	if !strings.Contains(fileContent, strings.ReplaceAll(expectedSetMode, "\n", " ")) {
		t.Errorf("Expected Mode setter to contain: %q", expectedSetMode)
	}
}
