//go:build !darwin

package app

import "github.com/egoist/mygo/ui"

type outputMenu struct{}

func (*outputMenu) discover(*settings)                {}
func (*outputMenu) close()                            {}
func (a *app) outputButton(c *ui.Context, _ ui.Color) { a.volumeButton(c, a.pal.text.Alpha(0.75)) }
