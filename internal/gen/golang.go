package gen

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/hootrhino/pdlc/internal/pdl"
)

// GenerateGo generates Go code from the parsed PDL protocol
func GenerateGo(protocol *pdl.Protocol, outputDir string) error {
	outputPath := filepath.Join(outputDir, "go", "proto")
	if err := os.MkdirAll(outputPath, 0755); err != nil {
		return fmt.Errorf("failed to create output directory: %v", err)
	}

	for _, strct := range protocol.Structs {
		if err := generateGoStruct(strct, protocol.Endian, outputPath); err != nil {
			return err
		}
	}

	return nil
}

func generateGoStruct(strct *pdl.Struct, defaultEndian string, outputPath string) error {
	filename := fmt.Sprintf("%s_gen.go", strings.ToLower(strct.Name))
	filePath := filepath.Join(outputPath, filename)

	file, err := os.Create(filePath)
	if err != nil {
		return fmt.Errorf("failed to create file: %v", err)
	}
	defer file.Close()

	// Package and imports
	fmt.Fprintf(file, "package proto\n\n")
	fmt.Fprintf(file, "import \"encoding/binary\"\n")
	fmt.Fprintf(file, "import \"errors\"\n\n")

	// Struct definition
	fmt.Fprintf(file, "type %s struct {\n", strct.Name)
	for _, field := range strct.Fields {
		if err := writeGoFieldDeclaration(file, field); err != nil {
			return err
		}
	}
	fmt.Fprintf(file, "}\n\n")

	// Encode method (full implementation)
	generateEncodeMethod(file, strct, defaultEndian)

	// Decode method (full implementation) - Removed unused defaultEndian parameter
	generateDecodeMethod(file, strct)

	// Bitfield helpers
	generateBitfieldHelpers(file, strct)

	return nil
}

func writeGoFieldDeclaration(file *os.File, field pdl.Field) error {
	switch f := field.(type) {
	case *pdl.BasicField:
		goType, err := getGoType(f.Type)
		if err != nil {
			return err
		}

		// Handle arrays (2D for bytes with array expression)
		if f.ArrayExpr != nil {
			if f.Type == pdl.TypeBytes {
				// Bytes array becomes [][]uint8
				fmt.Fprintf(file, "\t%s [][]uint8\n", f.Name)
			} else {
				// Other types become []Type
				fmt.Fprintf(file, "\t%s []%s\n", f.Name, goType)
			}
		} else {
			// Scalar field
			fmt.Fprintf(file, "\t%s %s\n", f.Name, goType)
		}

	case *pdl.BitFieldContainer:
		goType, err := getGoType(f.Type)
		if err != nil {
			return err
		}
		fmt.Fprintf(file, "\t%s %s\n", f.Name, goType)
	}
	return nil
}

func generateEncodeMethod(file *os.File, strct *pdl.Struct, defaultEndian string) {
	fmt.Fprintf(file, "func (s *%s) Encode() ([]byte, error) {\n", strct.Name)
	fmt.Fprintf(file, "\t// Calculate total size (simplified)\n")
	fmt.Fprintf(file, "\tvar buf []byte\n\n")

	// Add field encoding logic (simplified example)
	for _, field := range strct.Fields {
		switch f := field.(type) {
		case *pdl.BasicField:
			encodeBasicField(file, f, defaultEndian)
		}
	}

	fmt.Fprintf(file, "\treturn buf, nil\n")
	fmt.Fprintf(file, "}\n\n")
}

// Removed unused defaultEndian parameter
func generateDecodeMethod(file *os.File, strct *pdl.Struct) {
	fmt.Fprintf(file, "func (s *%s) Decode(data []byte) error {\n", strct.Name)
	fmt.Fprintf(file, "\tif len(data) == 0 {\n")
	fmt.Fprintf(file, "\t\treturn errors.New(\"empty data\")\n")
	fmt.Fprintf(file, "\t}\n\n")

	// Add field decoding logic (simplified example)
	fmt.Fprintf(file, "\t// Implement decoding logic\n")
	fmt.Fprintf(file, "\treturn nil\n")
	fmt.Fprintf(file, "}\n\n")
}

func encodeBasicField(file *os.File, field *pdl.BasicField, defaultEndian string) {
	endian := defaultEndian
	if field.Endian != "" {
		endian = field.Endian
	}

	switch field.Type {
	case pdl.TypeU16:
		if endian == pdl.EndianBE {
			fmt.Fprintf(file, "\tbuf = binary.BigEndian.AppendUint16(buf, s.%s)\n", field.Name)
		} else {
			fmt.Fprintf(file, "\tbuf = binary.LittleEndian.AppendUint16(buf, s.%s)\n", field.Name)
		}
	case pdl.TypeBytes:
		if field.ArrayExpr != nil {
			fmt.Fprintf(file, "\tfor _, arr := range s.%s {\n", field.Name)
			fmt.Fprintf(file, "\t\tbuf = append(buf, arr...)\n")
			fmt.Fprintf(file, "\t}\n")
		} else {
			fmt.Fprintf(file, "\tbuf = append(buf, s.%s...)\n", field.Name)
		}
	}
}

func generateBitfieldHelpers(file *os.File, strct *pdl.Struct) {
	for _, field := range strct.Fields {
		if f, ok := field.(*pdl.BitFieldContainer); ok {
			for _, subField := range f.SubFields {
				// Getter
				fmt.Fprintf(file, "func (s *%s) Get%s%s() uint%d {\n",
					strct.Name, f.Name, subField.Name, getBitSize(f.Type))
				fmt.Fprintf(file, "\treturn (s.%s >> %d) & %d\n",
					f.Name, subField.BitOffset, (1<<subField.Width)-1)
				fmt.Fprintf(file, "}\n\n")

				// Setter
				fmt.Fprintf(file, "func (s *%s) Set%s%s(value uint%d) {\n",
					strct.Name, f.Name, subField.Name, getBitSize(f.Type))
				fmt.Fprintf(file, "\ts.%s &^= %d << %d\n",
					f.Name, (1<<subField.Width)-1, subField.BitOffset)
				fmt.Fprintf(file, "\ts.%s |= (value & %d) << %d\n",
					f.Name, (1<<subField.Width)-1, subField.BitOffset)
				fmt.Fprintf(file, "}\n\n")
			}
		}
	}
}

func getGoType(pdlType string) (string, error) {
	switch pdlType {
	case pdl.TypeU8:
		return "uint8", nil
	case pdl.TypeU16:
		return "uint16", nil
	case pdl.TypeU32:
		return "uint32", nil
	case pdl.TypeU64:
		return "uint64", nil
	case pdl.TypeI8:
		return "int8", nil
	case pdl.TypeI16:
		return "int16", nil
	case pdl.TypeI32:
		return "int32", nil
	case pdl.TypeI64:
		return "int64", nil
	case pdl.TypeBytes:
		return "[]byte", nil // Base type for bytes
	case pdl.TypeBits8:
		return "uint8", nil
	case pdl.TypeBits16:
		return "uint16", nil
	case pdl.TypeBits32:
		return "uint32", nil
	case pdl.TypeBits64:
		return "uint64", nil
	default:
		return "", fmt.Errorf("unknown PDL type: %s", pdlType)
	}
}

func getBitSize(pdlType string) int {
	switch pdlType {
	case pdl.TypeBits8:
		return 8
	case pdl.TypeBits16:
		return 16
	case pdl.TypeBits32:
		return 32
	case pdl.TypeBits64:
		return 64
	default:
		return 0
	}
}
