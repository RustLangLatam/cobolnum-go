package record

import cobolnum "github.com/RustLangLatam/cobolnum-go"

// The root package renames its explicit-policy decoders; every call to them
// goes through this file.

func unpackPacked(p cobolnum.Pic, b []byte, pol cobolnum.SignPolicy) (cobolnum.Dec, error) {
	return p.UnpackPackedAs(b, pol)
}

func classifyPacked(p cobolnum.Pic, b []byte, pol cobolnum.SignPolicy) cobolnum.Class {
	return p.ClassifyPackedAs(b, pol)
}
