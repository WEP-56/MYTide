//go:build !windows

package app

import "github.com/egoist/mygo/ui"

func configureIslandWindow(uintptr) func()                 { return func() {} }
func islandDragging(uintptr) bool                          { return false }
func islandFullscreen(uintptr) bool                        { return false }
func islandDisplayKey(label string) string                 { return label }
func islandWindowScale(uintptr) float64                    { return 1 }
func setIslandWindowShape(uintptr, ui.Rect, bool, float64) {}
