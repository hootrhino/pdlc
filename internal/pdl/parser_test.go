package pdl

import (
	"testing"
)

// TestProtocolParsing tests basic protocol structure parsing
func TestProtocolParsing(t *testing.T) {
	input := `
	protocol TestProtocol {
		endian = le;

		struct Header {
			u16 version;
			u32 length;
		}
	}
	`

	proto, err := Parse(input)
	if err != nil {
		t.Fatalf("Parse failed: %v", err)
	}

	if proto == nil {
		t.Fatal("Expected protocol, got nil")
	}

	if proto.Endian != EndianLE {
		t.Errorf("Expected EndianLE, got %s", proto.Endian)
	}

	if len(proto.Structs) != 1 {
		t.Fatalf("Expected 1 struct, got %d", len(proto.Structs))
	}

	if proto.Structs[0].Name != "Header" {
		t.Errorf("Expected Header struct, got %s", proto.Structs[0].Name)
	}

	if len(proto.Structs[0].Fields) != 2 {
		t.Fatalf("Expected 2 fields in Header, got %d", len(proto.Structs[0].Fields))
	}
}

// TestStructFieldParsing tests parsing of various field types within structs
func TestStructFieldParsing(t *testing.T) {
	input := `
	protocol FieldTestProtocol {
		struct FieldTypes {
			u8  uint8Field;
			i8  int8Field;
			u16 uint16Field;
			i16 int16Field;
			u32 uint32Field;
			i32 int32Field;
			u64 uint64Field;
			i64 int64Field;
			bytes bytesField;

			u32 fixedArray[10];
			bytes dynamicArray[length];
			u16 bigEndianField @be;
			i32 littleEndianField @le;
		}
	}
	`

	proto, err := Parse(input)
	if err != nil {
		t.Fatalf("Parse failed: %v", err)
	}

	if len(proto.Structs) != 1 {
		t.Fatalf("Expected 1 struct, got %d", len(proto.Structs))
	}

	structDef := proto.Structs[0]
	if structDef.Name != "FieldTypes" {
		t.Errorf("Expected FieldTypes struct, got %s", structDef.Name)
	}

	if len(structDef.Fields) != 13 {
		t.Fatalf("Expected 13 fields, got %d", len(structDef.Fields))
	}

	// Test basic field types
	fieldTests := []struct {
		index int
		name  string
		typ   string
	}{
		{0, "uint8Field", TypeU8},
		{1, "int8Field", TypeI8},
		{2, "uint16Field", TypeU16},
		{3, "int16Field", TypeI16},
		{4, "uint32Field", TypeU32},
		{5, "int32Field", TypeI32},
		{6, "uint64Field", TypeU64},
		{7, "int64Field", TypeI64},
		{8, "bytesField", TypeBytes},
	}

	for _, tt := range fieldTests {
		field, ok := structDef.Fields[tt.index].(*BasicField)
		if !ok {
			t.Errorf("Field %d is not a BasicField", tt.index)
			continue
		}

		if field.Name != tt.name {
			t.Errorf("Field %d: expected name %s, got %s", tt.index, tt.name, field.Name)
		}

		if field.Type != tt.typ {
			t.Errorf("Field %d: expected type %s, got %s", tt.index, tt.typ, field.Type)
		}
	}

	// Test array field
	arrayField, ok := structDef.Fields[9].(*BasicField)
	if !ok {
		t.Error("Field 9 is not a BasicField")
	} else if arrayField.ArrayExpr == nil {
		t.Error("Fixed array should have an ArrayExpr")
	}

	// Test endian overrides
	beField, ok := structDef.Fields[11].(*BasicField)
	if !ok {
		t.Error("Field 11 is not a BasicField")
	} else if beField.Endian != EndianBE {
		t.Errorf("Expected endian %s, got %s", EndianBE, beField.Endian)
	}

	leField, ok := structDef.Fields[12].(*BasicField)
	if !ok {
		t.Error("Field 12 is not a BasicField")
	} else if leField.Endian != EndianLE {
		t.Errorf("Expected endian %s, got %s", EndianLE, leField.Endian)
	}
}

// TestBitfieldParsing tests parsing of bitfield containers and subfields
func TestBitfieldParsing(t *testing.T) {
	input := `
	protocol BitfieldProtocol {
		struct Status {
			bits8 flags {
				1 active;
				1 error;
				1 ready;
				5 reserved;
			}

			bits16 config {
				4 mode;
				2 priority;
				10 settings;
			}
		}
	}
	`

	proto, err := Parse(input)
	if err != nil {
		t.Fatalf("Parse failed: %v", err)
	}

	if len(proto.Structs) != 1 {
		t.Fatalf("Expected 1 struct, got %d", len(proto.Structs))
	}

	structDef := proto.Structs[0]
	if len(structDef.Fields) != 2 {
		t.Fatalf("Expected 2 fields, got %d", len(structDef.Fields))
	}

	// Test first bitfield container
	flagsField, ok := structDef.Fields[0].(*BitFieldContainer)
	if !ok {
		t.Fatal("First field is not a BitFieldContainer")
	}

	if flagsField.Name != "flags" {
		t.Errorf("Expected name 'flags', got %s", flagsField.Name)
	}

	if flagsField.Type != TypeBits8 {
		t.Errorf("Expected type %s, got %s", TypeBits8, flagsField.Type)
	}

	if len(flagsField.SubFields) != 4 {
		t.Fatalf("Expected 4 subfields, got %d", len(flagsField.SubFields))
	}

	if flagsField.SubFields[0].Name != "active" || flagsField.SubFields[0].Width != 1 {
		t.Error("Invalid active subfield definition")
	}

	if flagsField.SubFields[1].BitOffset != 1 {
		t.Errorf("Expected error bit offset 1, got %d", flagsField.SubFields[1].BitOffset)
	}

	// Test second bitfield container
	configField, ok := structDef.Fields[1].(*BitFieldContainer)
	if !ok {
		t.Fatal("Second field is not a BitFieldContainer")
	}

	if configField.Name != "config" {
		t.Errorf("Expected name 'config', got %s", configField.Name)
	}

	if configField.Type != TypeBits16 {
		t.Errorf("Expected type %s, got %s", TypeBits16, configField.Type)
	}
}

// TestNestedStructs tests parsing of nested struct definitions
func TestNestedStructs(t *testing.T) {
	input := `
	protocol NestedProtocol {
		struct Metadata {
			u32 timestamp;
			u8 checksum;
		}

		struct Packet {
			u16 id;
			Metadata meta;
			bytes payload;
		}
	}
	`

	proto, err := Parse(input)
	if err != nil {
		t.Fatalf("Parse failed: %v", err)
	}

	if len(proto.Structs) != 2 {
		t.Fatalf("Expected 2 structs, got %d", len(proto.Structs))
	}

	var packetStruct *Struct
	for _, s := range proto.Structs {
		if s.Name == "Packet" {
			packetStruct = s
			break
		}
	}

	if packetStruct == nil {
		t.Fatal("Packet struct not found")
	}

	if len(packetStruct.Fields) != 3 {
		t.Fatalf("Expected 3 fields in Packet struct, got %d", len(packetStruct.Fields))
	}

	// Check if Metadata field is properly parsed
	metaField, ok := packetStruct.Fields[1].(*BasicField)
	if !ok {
		t.Error("Second field in Packet is not a BasicField")
	} else if metaField.Name != "meta" || metaField.Type != "Metadata" {
		t.Errorf("Expected Metadata field, got %s (%s)", metaField.Name, metaField.Type)
	}
}

// TestArrayExpressions tests parsing of array length expressions
func TestArrayExpressions(t *testing.T) {
	input := `
	protocol ArrayProtocol {
		struct Data {
			u8 count;
			u16 items[count];
			bytes buffer[1024];
			u32 values[ (header.size + 3) / 4 ];
		}
	}
	`

	proto, err := Parse(input)
	if err != nil {
		t.Fatalf("Parse failed: %v", err)
	}

	if len(proto.Structs) != 1 {
		t.Fatalf("Expected 1 struct, got %d", len(proto.Structs))
	}

	structDef := proto.Structs[0]
	if len(structDef.Fields) != 4 {
		t.Fatalf("Expected 4 fields, got %d", len(structDef.Fields))
	}

	// Test dynamic array
	itemsField, ok := structDef.Fields[1].(*BasicField)
	if !ok {
		t.Error("Second field is not a BasicField")
	} else if itemsField.ArrayExpr == nil {
		t.Error("items field should have an ArrayExpr")
	}

	// Test fixed-size array
	bufferField, ok := structDef.Fields[2].(*BasicField)
	if !ok {
		t.Error("Third field is not a BasicField")
	} else if bufferField.ArrayExpr == nil {
		t.Error("buffer field should have an ArrayExpr")
	}
}

// TestErrorConditions tests various error conditions in PDL syntax
func TestErrorConditions(t *testing.T) {
	testCases := []struct {
		name    string
		input   string
		wantErr bool
	}{
		{
			name: "unclosed_protocol",
			input: `
			protocol BadProtocol {
				endian = be;
			`,
			wantErr: true,
		},
		{
			name: "unclosed_struct",
			input: `
			protocol BadProtocol {
				struct BadStruct {
					u8 field;
			}
			`,
			wantErr: true,
		},
		{
			name: "invalid_type",
			input: `
			protocol BadProtocol {
				struct BadStruct {
					invalidType field;
				}
			}
			`,
			wantErr: true,
		},
		{
			name: "bitfield_width_mismatch",
			input: `
			protocol BadProtocol {
				struct BadStruct {
					bits8 flags {
						4 first;
						5 second; // Total 9 bits in 8-bit container
					}
				}
			}
			`,
			wantErr: true,
		},
		{
			name: "invalid_endian",
			input: `
			protocol BadProtocol {
				endian = invalid;
			}
			`,
			wantErr: true,
		},
		{
			name: "invalid_endian_override",
			input: `
			protocol BadProtocol {
				struct BadStruct {
					u32 field @invalid;
				}
			}
			`,
			wantErr: true,
		},
		{
			name: "invalid_bitfield_type",
			input: `
			protocol BadProtocol {
				struct BadStruct {
					bits12 invalid {
						4 field;
					}
				}
			}
			`,
			wantErr: true,
		},
		{
			name: "negative_bit_width",
			input: `
			protocol BadProtocol {
				struct BadStruct {
					bits8 flags {
						-1 invalid;
					}
				}
			}
			`,
			wantErr: true,
		},
		{
			name: "struct_outside_protocol",
			input: `
			struct BadStruct {
				u8 field;
			}
			`,
			wantErr: true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := Parse(tc.input)
			if (err != nil) != tc.wantErr {
				t.Errorf("Parse() error = %v, wantErr %v", err, tc.wantErr)
			}
		})
	}
}

// TestCommentsAndWhitespace tests parsing with various comment styles and whitespace
func TestCommentsAndWhitespace(t *testing.T) {
	input := `
	/* This is a multi-line
	 comment before protocol */
	protocol CommentTest {
		endian = le;  // Line comment after code

		struct Test {
			u8 field; // Field comment
			// This is a comment line that should be ignored
			u16 anotherField; /* Inline comment */
		}
	}
	/* Trailing comment after protocol */
	`

	proto, err := Parse(input)
	if err != nil {
		t.Fatalf("Parse failed: %v", err)
	}

	if proto.Endian != EndianLE {
		t.Errorf("Expected EndianLE, got %s", proto.Endian)
	}

	if len(proto.Structs) != 1 {
		t.Fatalf("Expected 1 struct, got %d", len(proto.Structs))
	}

	structDef := proto.Structs[0]
	if len(structDef.Fields) != 2 {
		t.Fatalf("Expected 2 fields, got %d", len(structDef.Fields))
	}
}

// TestMultipleStructs tests parsing of protocols with multiple structs
func TestMultipleStructs(t *testing.T) {
	input := `
	protocol MultiStructProtocol {
		endian = be;

		struct First {
			u8 a;
		}

		struct Second {
			u16 b;
		}

		struct Third {
			u32 c;
		}
	}
	`

	proto, err := Parse(input)
	if err != nil {
		t.Fatalf("Parse failed: %v", err)
	}

	if len(proto.Structs) != 3 {
		t.Fatalf("Expected 3 structs, got %d", len(proto.Structs))
	}

	structNames := make(map[string]bool)
	for _, s := range proto.Structs {
		structNames[s.Name] = true
	}

	expectedStructs := []string{"First", "Second", "Third"}
	for _, name := range expectedStructs {
		if !structNames[name] {
			t.Errorf("Struct %s not found", name)
		}
	}
}
