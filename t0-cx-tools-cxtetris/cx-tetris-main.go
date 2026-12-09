// Command cx-tetris is cx with the tcell library of github.com/0magnet/cx-tcell
// and the sound library of github.com/0magnet/cx-sound, the cx the CX Tetris
// runs on.
package main

import (
	cxsound "github.com/0magnet/cx-sound"
	cxtcell "github.com/0magnet/cx-tcell"
	cx "github.com/skycoin/skycoin-cx/t11-cx-command-cx"
)

func main() { cx.MainWithLibraries(cxtcell.Library(), cxsound.Library()) }
