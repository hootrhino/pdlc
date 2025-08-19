package pdl

// Endian constants
const (
	EndianBE = "be" // Big-endian
	EndianLE = "le" // Little-endian
)

// Type constants
const (
	TypeU8     = "u8"
	TypeU16    = "u16"
	TypeU32    = "u32"
	TypeU64    = "u64"
	TypeI8     = "i8"
	TypeI16    = "i16"
	TypeI32    = "i32"
	TypeI64    = "i64"
	TypeBytes  = "bytes"
	TypeBits8  = "bits8"
	TypeBits16 = "bits16"
	TypeBits32 = "bits32"
	TypeBits64 = "bits64"
)

// Protocol represents an entire protocol definition
type Protocol struct {
	Endian  string    // be or le (uses EndianBE/EndianLE constants)
	Structs []*Struct // All defined structs
}

// Struct represents a struct definition
type Struct struct {
	Name   string  // Struct name
	Fields []Field // Fields in the struct
}

// Field is an interface representing any type of field in a struct
type Field interface{}

// BasicField represents a basic field with type and attributes
type BasicField struct {
	Name             string // Field name
	Type             string // One of the Type* constants
	Offset           Expr   // Optional offset expression
	Endian           string // Optional endian override (EndianBE/EndianLE)
	ArrayExpr        Expr   // Optional array length expression
	LenExpr          Expr   // Optional length expression (for bytes)
	ConstValue       string // Optional constant value
	ParentStructName string
}

// BitFieldContainer represents a container for bit fields
type BitFieldContainer struct {
	Name             string         // Container name
	Type             string         // One of the TypeBits* constants
	Offset           Expr           // Optional offset expression
	SubFields        []*BitSubField // Sub-fields within the container
	ParentStructName string
}

// BitSubField represents a sub-field within a bit container
type BitSubField struct {
	Name      string // Sub-field name
	Width     int    // Number of bits
	BitOffset int    // Calculated bit offset within container
}

// Expr represents an expression in the PDL (for offsets, lengths, etc.)
// Renamed from "Expression" to match usage in expr package
type Expr interface{}

// IdentExpr represents an identifier in an expression
type IdentExpr struct {
	Name string // Identifier name (e.g., field name)
}

// IntExpr represents an integer literal in an expression
type IntExpr struct {
	Value int // Numeric value
}

// BinOpExpr represents a binary operation in an expression
type BinOpExpr struct {
	Op    string // +, -, *
	Left  Expr   // Left operand
	Right Expr   // Right operand
}
