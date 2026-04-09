package main

import (
	"sync"

	abcitypes "github.com/cometbft/cometbft/abci/types"
)

type App struct {
	abcitypes.BaseApplication
	state       *State
	pendinState *State
	mu          sync.Mutex
	height      uint64
}
