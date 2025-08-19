package pdl

import (
	"fmt"
	"strconv"
	"strings"
)

// Parse state: tracks current parsing position
type parseState int

const (
	stateProtocol   parseState = iota // Outside protocol block
	stateInProtocol                   // Inside protocol block
	stateInStruct                     // Inside struct
	stateInBitfield                   // Inside bitfield
)

// Parse parses a PDL string and returns a Protocol
func Parse(input string) (*Protocol, error) {
	protocol := &Protocol{
		Endian: EndianBE, // Default to big-endian
	}

	lines := strings.Split(input, "\n")
	state := stateProtocol
	var currentStruct *Struct
	var currentBitfield *BitFieldContainer
	var bitfieldTotalWidth int
	inMultiLineComment := false // Track multi-line comment state across lines

	for i, line := range lines {
		lineNum := i + 1
		originalLine := line // Preserve original for error messages
		line = strings.TrimSpace(line)

		// Process multi-line comments with state preservation across lines
		line, inMultiLineComment = processMultiLineComment(line, inMultiLineComment)

		// Skip empty lines and single-line comments after comment processing
		if line == "" || strings.HasPrefix(line, "//") {
			continue
		}

		// Allow content before protocol only if in multi-line comment
		if state == stateProtocol && !strings.HasPrefix(line, "protocol ") {
			if !inMultiLineComment {
				return nil, fmt.Errorf("line %d: content must be inside protocol block (found: %q)",
					lineNum, originalLine)
			}
			continue
		}

		// Handle protocol block start
		if strings.HasPrefix(line, "protocol ") {
			if state != stateProtocol {
				return nil, fmt.Errorf("line %d: nested protocol definitions not allowed", lineNum)
			}
			if !strings.HasSuffix(line, "{") {
				return nil, fmt.Errorf("line %d: protocol definition must end with '{'", lineNum)
			}
			state = stateInProtocol
			continue
		}

		// Handle closing braces for different blocks
		if line == "}" {
			switch state {
			case stateInBitfield:
				expectedWidth, err := getBitfieldTypeWidth(currentBitfield.Type)
				if err != nil {
					return nil, fmt.Errorf("line %d: %v", lineNum, err)
				}
				if bitfieldTotalWidth != expectedWidth {
					return nil, fmt.Errorf("line %d: bitfield width mismatch (expected %d, got %d)",
						lineNum, expectedWidth, bitfieldTotalWidth)
				}
				currentStruct.Fields = append(currentStruct.Fields, currentBitfield)
				currentBitfield = nil
				bitfieldTotalWidth = 0
				state = stateInStruct
			case stateInStruct:
				currentStruct = nil
				state = stateInProtocol
			case stateInProtocol:
				state = stateProtocol
			default:
				return nil, fmt.Errorf("line %d: unexpected '}'", lineNum)
			}
			continue
		}

		// Validate content is inside protocol block
		if state != stateInProtocol && state != stateInStruct && state != stateInBitfield {
			return nil, fmt.Errorf("line %d: content must be inside protocol block", lineNum)
		}

		// Parse endian declaration
		if strings.HasPrefix(line, "endian =") && state == stateInProtocol {
			parts := strings.SplitN(line, "=", 2)
			if len(parts) != 2 {
				return nil, fmt.Errorf("line %d: invalid endian syntax", lineNum)
			}
			endian := strings.TrimSpace(parts[1])
			endian = strings.Split(endian, ";")[0] // Remove trailing semicolon
			if endian != EndianBE && endian != EndianLE {
				return nil, fmt.Errorf("line %d: invalid endian %q", lineNum, endian)
			}
			protocol.Endian = endian
			continue
		}

		// Parse struct definitions
		if strings.HasPrefix(line, "struct ") && state == stateInProtocol {
			structName := strings.TrimPrefix(line, "struct ")
			structName = strings.TrimSpace(structName)
			if !strings.HasSuffix(structName, "{") {
				return nil, fmt.Errorf("line %d: struct must end with '{'", lineNum)
			}
			structName = strings.TrimSuffix(structName, "{")
			structName = strings.TrimSpace(structName)
			if structName == "" {
				return nil, fmt.Errorf("line %d: invalid struct name", lineNum)
			}

			currentStruct = &Struct{Name: structName}
			protocol.Structs = append(protocol.Structs, currentStruct)
			state = stateInStruct
			continue
		}

		// Parse fields inside structs
		if state == stateInStruct {
			// Handle bitfield containers
			if strings.HasPrefix(line, "bits") && strings.Contains(line, "{") {
				parts := strings.SplitN(line, " ", 2)
				if len(parts) < 2 {
					return nil, fmt.Errorf("line %d: invalid bitfield definition", lineNum)
				}
				bitType := parts[0]
				if !isValidBitfieldType(bitType) {
					return nil, fmt.Errorf("line %d: invalid bitfield type %s", lineNum, bitType)
				}

				namePart := strings.TrimSpace(parts[1])
				namePart = strings.TrimSuffix(namePart, "{")
				namePart = strings.TrimSpace(namePart)
				if namePart == "" {
					return nil, fmt.Errorf("line %d: bitfield missing name", lineNum)
				}

				currentBitfield = &BitFieldContainer{Name: namePart, Type: bitType}
				bitfieldTotalWidth = 0
				state = stateInBitfield
				continue
			}

			// Handle basic fields
			if strings.Contains(line, ";") {
				fieldLine := strings.Split(line, ";")[0]
				fieldLine = strings.TrimSpace(fieldLine)
				if fieldLine == "" {
					continue
				}

				parts := strings.SplitN(fieldLine, " ", 2)
				if len(parts) != 2 {
					return nil, fmt.Errorf("line %d: invalid field definition %q", lineNum, line)
				}
				fieldType, fieldName := parts[0], strings.TrimSpace(parts[1])

				if !isValidBasicType(fieldType) && !isStructType(fieldType, protocol.Structs) {
					return nil, fmt.Errorf("line %d: invalid field type %s", lineNum, fieldType)
				}

				// Parse array expressions
				var arrayExpr Expr
				if strings.Contains(fieldName, "[") && strings.Contains(fieldName, "]") {
					nameParts := strings.SplitN(fieldName, "[", 2)
					if len(nameParts) != 2 {
						return nil, fmt.Errorf("line %d: invalid array syntax", lineNum)
					}
					fieldName = nameParts[0]
					arrayStr := strings.TrimSuffix(nameParts[1], "]")
					arrayExpr = parseSimpleExpr(arrayStr)
				}

				// Parse endianness overrides
				var endianOverride string
				if strings.Contains(fieldName, "@") {
					nameParts := strings.SplitN(fieldName, "@", 2)
					if len(nameParts) != 2 {
						return nil, fmt.Errorf("line %d: invalid endian syntax", lineNum)
					}
					fieldName, endianOverride = nameParts[0], strings.TrimSpace(nameParts[1])
					if endianOverride != EndianBE && endianOverride != EndianLE {
						return nil, fmt.Errorf("line %d: invalid endian %s", lineNum, endianOverride)
					}
				}

				currentStruct.Fields = append(currentStruct.Fields, &BasicField{
					Name:      fieldName,
					Type:      fieldType,
					Endian:    endianOverride,
					ArrayExpr: arrayExpr,
				})
				continue
			}

			return nil, fmt.Errorf("line %d: invalid syntax inside struct: %q", lineNum, line)
		}

		// Parse subfields inside bitfields
		if state == stateInBitfield && currentBitfield != nil {
			if !strings.Contains(line, ";") {
				return nil, fmt.Errorf("line %d: bitfield subitems must end with ';'", lineNum)
			}
			subLine := strings.Split(line, ";")[0]
			subLine = strings.TrimSpace(subLine)
			parts := strings.SplitN(subLine, " ", 2)
			if len(parts) != 2 {
				return nil, fmt.Errorf("line %d: invalid bitfield subitem %q", lineNum, line)
			}

			widthStr, subName := parts[0], strings.TrimSpace(parts[1])
			width, err := strconv.Atoi(widthStr)
			if err != nil || width <= 0 {
				return nil, fmt.Errorf("line %d: invalid bit width %s", lineNum, widthStr)
			}

			subField := &BitSubField{
				Name:      subName,
				Width:     width,
				BitOffset: bitfieldTotalWidth,
			}
			currentBitfield.SubFields = append(currentBitfield.SubFields, subField)
			bitfieldTotalWidth += width
			continue
		}
	}

	// Final validation
	if state != stateProtocol {
		return nil, fmt.Errorf("unclosed block at end of file (state: %v)", state)
	}
	if inMultiLineComment {
		return nil, fmt.Errorf("unclosed multi-line comment at end of file")
	}

	return protocol, nil
}

// processMultiLineComment handles multi-line comment parsing with state preservation
// Returns: (processed line, updated in-comment state)
func processMultiLineComment(line string, inComment bool) (string, bool) {
	// If not in comment and no comment start, return as-is
	if !inComment && !strings.Contains(line, "/*") {
		return line, false
	}

	result := []rune{}
	current := []rune(line)
	i := 0
	n := len(current)

	for i < n {
		// If in comment, look for end marker
		if inComment {
			if i+1 < n && current[i] == '*' && current[i+1] == '/' {
				inComment = false
				i += 2 // Skip past "*/"
				continue
			}
			// Skip comment content
			i++
		} else {
			// Not in comment - look for start marker
			if i+1 < n && current[i] == '/' && current[i+1] == '*' {
				inComment = true
				i += 2 // Skip past "/*"
				continue
			}
			// Add non-comment character to result
			result = append(result, current[i])
			i++
		}
	}

	// Convert back to string and trim whitespace
	processed := strings.TrimSpace(string(result))
	return processed, inComment
}

// Helper function: check if type is a valid basic type
func isValidBasicType(t string) bool {
	switch t {
	case TypeU8, TypeU16, TypeU32, TypeU64,
		TypeI8, TypeI16, TypeI32, TypeI64,
		TypeBytes:
		return true
	default:
		return false
	}
}

// Helper function: check if type is a valid bitfield type
func isValidBitfieldType(t string) bool {
	switch t {
	case TypeBits8, TypeBits16, TypeBits32, TypeBits64:
		return true
	default:
		return false
	}
}

// Helper function: get total width for bitfield type
func getBitfieldTypeWidth(t string) (int, error) {
	switch t {
	case TypeBits8:
		return 8, nil
	case TypeBits16:
		return 16, nil
	case TypeBits32:
		return 32, nil
	case TypeBits64:
		return 64, nil
	default:
		return 0, fmt.Errorf("invalid bitfield type %s", t)
	}
}

// Helper function: check if type is a defined struct type
func isStructType(t string, structs []*Struct) bool {
	for _, s := range structs {
		if s.Name == t {
			return true
		}
	}
	return false
}

// Simple expression parser
func parseSimpleExpr(s string) Expr {
	s = strings.TrimSpace(s)
	if num, err := strconv.Atoi(s); err == nil {
		return &IntExpr{Value: num}
	}
	return &IdentExpr{Name: s}
}
