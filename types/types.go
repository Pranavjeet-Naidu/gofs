package types

import "sync"

type GoFSState struct {
	UpperDir string
	LowerDir string
	Mu sync.Mutex //thread safety for CoW
}