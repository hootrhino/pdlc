package gen

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/hootrhino/pdlc/internal/pdl"
)

// GenerateC generates C code from the parsed PDL protocol
func GenerateC(protocol *pdl.Protocol, outputDir string) error {
	outputPath := filepath.Join(outputDir, "c")
	if err := os.MkdirAll(outputPath, 0755); err != nil {
		return fmt.Errorf("failed to create output directory: %v", err)
	}

	// Generate header file
	filename := "protocol.h"
	filePath := filepath.Join(outputPath, filename)
	file, err := os.Create(filePath)
	if err != nil {
		return fmt.Errorf("failed to create C header: %v", err)
	}
	defer file.Close()

	// Write header guard
	guard := strings.ToUpper("PROTOCOL_H")
	fmt.Fprintf(file, "#ifndef %s\n", guard)
	fmt.Fprintf(file, "#define %s\n\n", guard)

	// Write endian definitions
	fmt.Fprintf(file, "// Endian configuration (generated from PDL)\n")
	if protocol.Endian == pdl.EndianBE {
		fmt.Fprintf(file, "#define PDL_BIG_ENDIAN 1\n")
		fmt.Fprintf(file, "#define PDL_LITTLE_ENDIAN 0\n")
	} else {
		fmt.Fprintf(file, "#define PDL_BIG_ENDIAN 0\n")
		fmt.Fprintf(file, "#define PDL_LITTLE_ENDIAN 1\n")
	}
	fmt.Fprintf(file, "\n")

	// Generate structs
	for _, strct := range protocol.Structs {
		if err := generateCStruct(file, strct); err != nil {
			return err
		}
	}

	// Close header guard
	fmt.Fprintf(file, "#endif // %s\n", guard)
	return nil
}

// generateCStruct generates a C struct definition
func generateCStruct(file *os.File, strct *pdl.Struct) error {
	fmt.Fprintf(file, "// Generated struct for %s\n", strct.Name)
	fmt.Fprintf(file, "struct %s {\n", strct.Name)

	for _, field := range strct.Fields {
		switch f := field.(type) {
		case *pdl.BasicField:
			// Handle basic fields
			cType, err := getCType(f.Type)
			if err != nil {
				return err
			}

			// Handle arrays
			if f.ArrayExpr != nil {
				// Note: In real implementation, evaluate f.ArrayExpr to get length
				fmt.Fprintf(file, "\t%s %s[/* dynamic length */];\n", cType, f.Name)
			} else if f.Type == pdl.TypeBytes && f.LenExpr != nil {
				// Handle byte arrays with length
				fmt.Fprintf(file, "\tuint8_t %s[/* length from expr */];\n", f.Name)
			} else {
				fmt.Fprintf(file, "\t%s %s;\n", cType, f.Name)
			}

		case *pdl.BitFieldContainer:
			// Handle bitfield containers
			cType, err := getCType(f.Type)
			if err != nil {
				return err
			}
			fmt.Fprintf(file, "\t%s %s; // Bitfield container\n", cType, f.Name)

			// Generate bitfield access macros
			for _, subField := range f.SubFields {
				macroName := fmt.Sprintf("%s_%s_%s", strct.Name, f.Name, subField.Name)
				fmt.Fprintf(file, "#define GET_%s(obj) (((obj)->%s >> %d) & %d)\n",
					macroName, f.Name, subField.BitOffset, (1<<subField.Width)-1)
				fmt.Fprintf(file, "#define SET_%s(obj, val) ((obj)->%s = (((obj)->%s & ~(%d << %d)) | (((val) & %d) << %d)))\n",
					macroName, f.Name, f.Name, (1<<subField.Width)-1, subField.BitOffset,
					(1<<subField.Width)-1, subField.BitOffset)
			}
		}
	}

	fmt.Fprintf(file, "} __attribute__((packed));\n\n") // Packed to avoid padding
	return nil
}

// getCType maps PDL types to C types
func getCType(pdlType string) (string, error) {
	switch pdlType {
	case pdl.TypeU8:
		return "uint8_t", nil
	case pdl.TypeU16:
		return "uint16_t", nil
	case pdl.TypeU32:
		return "uint32_t", nil
	case pdl.TypeU64:
		return "uint64_t", nil
	case pdl.TypeI8:
		return "int8_t", nil
	case pdl.TypeI16:
		return "int16_t", nil
	case pdl.TypeI32:
		return "int32_t", nil
	case pdl.TypeI64:
		return "int64_t", nil
	case pdl.TypeBits8, pdl.TypeBits16, pdl.TypeBits32, pdl.TypeBits64:
		return getCType(strings.TrimPrefix(pdlType, "bits")) // e.g., bits32 → uint32_t
	case pdl.TypeBytes:
		return "uint8_t", nil // Bytes are handled as uint8_t arrays
	default:
		return "", fmt.Errorf("unknown PDL type: %s", pdlType)
	}
}
