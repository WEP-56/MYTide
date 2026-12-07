// Package envsnapshot deliberately reads the environment before package main initializes.
package envsnapshot

import "os"

var Variable = os.Environ()
var Init []string

func init() { Init = os.Environ() }
