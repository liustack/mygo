//go:build darwin && !ios

package ui

// AppKit's scroll views go past their ends under a touchpad.
func init() { newElastic = newElasticScroller }
