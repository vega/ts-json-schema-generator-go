// Package config holds generator configuration, mirroring src/Config.ts.
package config

import "strings"

// Expose selects which types get their own definition in the output.
type Expose string

// Valid Expose values.
const (
	ExposeAll    Expose = "all"
	ExposeNone   Expose = "none"
	ExposeExport Expose = "export"
)

// JSDocMode selects how much JSDoc is carried over into the schema.
type JSDocMode string

// Valid JSDocMode values.
const (
	JSDocNone     JSDocMode = "none"
	JSDocBasic    JSDocMode = "basic"
	JSDocExtended JSDocMode = "extended"
)

// DiscriminatorType selects the encoding used for discriminated unions.
type DiscriminatorType string

// Valid DiscriminatorType values.
const (
	DiscriminatorJSONSchema DiscriminatorType = "json-schema"
	DiscriminatorOpenAPI    DiscriminatorType = "open-api"
)

// FunctionOptions selects how function types are handled.
type FunctionOptions string

// Valid FunctionOptions values.
const (
	FunctionsFail    FunctionOptions = "fail"
	FunctionsComment FunctionOptions = "comment"
	FunctionsHide    FunctionOptions = "hide"
)

// Config is the full set of generator options. Use Default for the defaults;
// the zero value is not a usable configuration.
//
// The JSON names are the option names of src/Config.ts. Unlike there, "type"
// only decodes from an array of names, not from a single string.
type Config struct {
	// Path is a glob pattern for source TypeScript files to process. If not
	// provided, falls back to files from tsconfig.
	Path string `json:"path"`
	// Types are the type names to generate schemas for; "*" means all. A
	// name may be qualified with its file as "<file>#<name>" (see
	// SplitTypeName).
	Types []string `json:"type"`
	// Minify controls whitespace in the output JSON.
	Minify bool `json:"minify"`
	// SchemaID sets the $id property of the generated schema.
	SchemaID string `json:"schemaId"`
	// Tsconfig is the path to a tsconfig.json used for compilation.
	Tsconfig string `json:"tsconfig"`
	Expose   Expose `json:"expose"`
	// TopRef wraps the root type in a $ref definition.
	TopRef bool      `json:"topRef"`
	JSDoc  JSDocMode `json:"jsDoc"`
	// MarkdownDescription adds markdownDescription alongside description.
	MarkdownDescription bool `json:"markdownDescription"`
	// FullDescription includes the raw JSDoc comment as fullDescription.
	FullDescription bool `json:"fullDescription"`
	// SortProps sorts object properties alphabetically.
	SortProps bool `json:"sortProps"`
	// StrictTuples disallows additional items on tuples.
	StrictTuples bool `json:"strictTuples"`
	// SkipTypeCheck skips TypeScript semantic diagnostics.
	SkipTypeCheck bool `json:"skipTypeCheck"`
	// EncodeRefs URI-encodes $ref values.
	EncodeRefs bool `json:"encodeRefs"`
	// ExtraTags are additional JSDoc tag names to include in the schema.
	ExtraTags []string `json:"extraTags"`
	// AdditionalProperties is the default for objects without index signatures.
	AdditionalProperties bool              `json:"additionalProperties"`
	DiscriminatorType    DiscriminatorType `json:"discriminatorType"`
	Functions            FunctionOptions   `json:"functions"`
}

// Default returns the default configuration (DEFAULT_CONFIG in src/Config.ts).
func Default() *Config {
	return &Config{
		Expose:            ExposeExport,
		TopRef:            true,
		JSDoc:             JSDocExtended,
		SortProps:         true,
		EncodeRefs:        true,
		DiscriminatorType: DiscriminatorJSONSchema,
		Functions:         FunctionsComment,
	}
}

// SplitTypeName splits a type name qualified with its file, "<file>#<name>",
// into the file and the name. A name without "#" has no file. The
// qualification is an extension: names in src/Config.ts are always looked up
// across the whole program, so a type exported by several files is ambiguous
// there. "#" cannot occur in a TypeScript name, so the last one separates them.
func SplitTypeName(typeName string) (file, name string) {
	if i := strings.LastIndexByte(typeName, '#'); i >= 0 {
		return typeName[:i], typeName[i+1:]
	}
	return "", typeName
}
