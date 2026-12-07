// Package androidhelpers packages the generic Android plugin runner and reads its install location.
package androidhelpers

// Environment reads immutable properties of this APK's Android process.
//
//mygo:native
type Environment interface {
	Snapshot() (Info, error)
}

type Info struct {
	Directory string
	SDK       int
}
