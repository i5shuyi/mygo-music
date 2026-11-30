//go:build !darwin

package app

import "github.com/egoist/mygo/ui"

const outputButtonSpace = 0

type outputMenu struct{}

func (*outputMenu) discover(*settings)          {}
func (*outputMenu) close()                      {}
func (*app) outputButton(*ui.Context, ui.Color) {}
