//go:build !darwin

package app

import "github.com/egoist/mygo/ui"

type outputMenu struct{}

func (*outputMenu) close()                      {}
func (*app) outputButton(*ui.Context, ui.Color) {}
